package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func testPackage(t *testing.T, name string) []byte {
	t.Helper()
	var b bytes.Buffer
	z := zip.NewWriter(&b)
	f, e := z.Create(name)
	if e != nil {
		t.Fatal(e)
	}
	f.Write([]byte("test binary"))
	if e = z.Close(); e != nil {
		t.Fatal(e)
	}
	return b.Bytes()
}
func TestSignedUpdates(t *testing.T) {
	pub, key, e := ed25519.GenerateKey(rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	sign := func(b []byte) string { return base64.StdEncoding.EncodeToString(ed25519.Sign(key, b)) }
	zipdata := testPackage(t, "VOID-Control.exe")
	r := releaseIndex{Version: "1.10.0"}
	r.Windows = sign(append([]byte("VOID Control package\n1.10.0\nwindows\n"), zipdata...))
	r.Darwin = sign(append([]byte("VOID Control package\n1.10.0\ndarwin\n"), []byte("apple")...))
	r.Signature = sign([]byte(fmt.Sprintf("VOID Control update\n%s\n%s\n%s\n", r.Version, r.Windows, r.Darwin)))
	raw, _ := json.Marshal(r)
	calls := 0
	getter := func(ctx context.Context, path, cache string, limit int64) ([]byte, error) {
		calls++
		if path == "latest.json" {
			return raw, nil
		}
		if path != "VOID-Control-Windows-x64.zip" {
			t.Fatal("unexpected endpoint")
		}
		return zipdata, nil
	}
	p, err := fetchRelease(context.Background(), pub, "1.9.8", "windows", getter)
	if err != nil || !p.valid(pub, "windows") || p.valid(pub, "darwin") || calls != 2 {
		t.Fatal("invalid signature flow", err)
	}
	for _, v := range []string{"1.10.0", "1.11.0", "2.0.0"} {
		calls = 0
		next, err := fetchRelease(context.Background(), pub, v, "windows", getter)
		if err != nil || len(next.data) != 0 || calls != 1 {
			t.Fatal("downgrade or reinstall", v)
		}
	}
	for _, v := range []string{"01.10.1", "1.14", "2.0.1-rc", "2.00.1", "2.0.0.0", "1.X.0", "99999999999999999.0.0"} {
		if newer(v, desktopVersion) {
			t.Fatal("invalid version accepted", v)
		}
	}
	p.data[12] ^= 1
	if p.valid(pub, "windows") {
		t.Fatal("tampered package")
	}
	if _, err = fetchRelease(context.Background(), pub, "1.0.0", "windows", getter); err == nil {
		t.Fatal("tampered download")
	}
	r.Version = "2.0.0"
	raw, _ = json.Marshal(r)
	calls = 0
	if _, err = fetchRelease(context.Background(), pub, "1.0.0", "windows", getter); err == nil || calls != 1 {
		t.Fatal("tampered manifest")
	}
}
func TestInstallationRollback(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "VOID-Control.exe")
	if err := os.WriteFile(target, []byte("prior"), 0700); err != nil {
		t.Fatal(err)
	}
	stage := t.TempDir()
	archive := testPackage(t, "VOID-Control.exe")
	if err := extractRelease(archive, "windows", stage); err != nil {
		t.Fatal(err)
	}
	if err := extractRelease(testPackage(t, "../VOID-Control.exe"), "windows", t.TempDir()); err == nil {
		t.Fatal("invalid entry")
	}
	fail := func(string, string) error { return errors.New("launch denied") }
	if err := replaceInstallation(target, stage, "0.7.0", fail); err == nil {
		t.Fatal("failed startup ignored")
	}
	read := func(f string) string {
		b, e := os.ReadFile(f)
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	if read(target) != "prior" {
		t.Fatal("rollback failed")
	}
	if err := replaceInstallation(target, stage, "0.7.0", func(string, string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if read(target) != "test binary" || read(filepath.Join(stage, "previous")) != "prior" {
		t.Fatal("release missing")
	}
	if _, err := installationPath(filepath.Join(dir, "Other.exe"), "windows"); err == nil {
		t.Fatal("wrong target")
	}
	if _, err := installationPath(filepath.Join(dir, "VOID Control.app", "Contents", "MacOS", "void-control"), "darwin"); err != nil {
		t.Fatal(err)
	}
}
func TestAvoidActiveUpdate(t *testing.T) {
	a := testClient(t, "A")
	a.Update.Ready = true
	for i := range 5 {
		switch i {
		case 0:
			a.Chat.Working = true
		case 1:
			a.Project.Working = true
		case 2:
			a.Busy = "working"
		case 3:
			a.db.Outbox = []Event{{Kind: "chat"}}
		case 4:
			a.Online = true
			a.PeerBusy = true
		}
		if _, e := a.action(Request{Op: "installUpdate"}); e == nil {
			t.Fatal("installed while busy")
		}
		a.Busy = ""
		a.Chat.Working = false
		a.Project.Working = false
		a.db.Outbox = nil
		a.PeerBusy = false
	}
	if _, err := a.action(Request{Op: "autoUpdate", Mode: "off"}); err != nil {
		t.Fatal(err)
	}
	if _, err := a.action(Request{Op: "installUpdate"}); err == nil {
		t.Fatal("disabled update")
	}
	b := &App{file: a.file}
	if err := b.load(); err != nil || !b.Update.Disabled {
		t.Fatal("opt out not saved")
	}
}
func TestReleasePackages(t *testing.T) {
	if os.Getenv("VC_CHECK_RELEASE") != "yes" {
		t.Skip("run after signing")
	}
	file := func(name string) []byte {
		b, e := os.ReadFile(filepath.Join("..", "release", name))
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	p := packageDownload{}
	if json.Unmarshal(file("latest.json"), &p.index) != nil || !p.index.valid(publisher()) || p.index.Version != desktopVersion {
		t.Fatal("wrong index")
	}
	for _, platform := range []string{"windows", "darwin"} {
		p.data = file(archiveName(platform))
		if !p.valid(publisher(), platform) {
			t.Fatal("signature", platform)
		}
		if err := extractRelease(p.data, platform, t.TempDir()); err != nil {
			t.Fatal(platform, err)
		}
	}
}
func TestPublishedManifest(t *testing.T) {
	if os.Getenv("VC_CHECK_PUBLISHED") != "yes" {
		t.Skip("publisher check only")
	}
	for _, platform := range []string{"windows", "darwin"} {
		p, err := fetchRelease(context.Background(), publisher(), "0.5.0", platform, releaseFile)
		if err != nil || p.index.Version != desktopVersion || !p.valid(publisher(), platform) {
			t.Fatal("invalid remote package", platform, err)
		}
		t.Log("verified", platform, len(p.data))
	}
}
