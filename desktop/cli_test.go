package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestMacCLIFinder(t *testing.T) {
	for _, layout := range []string{
		"Applications/ChatGPT.app/Contents/Resources/codex-cli/bin",
		"Users/owner/Applications/ChatGPT.app/Contents/Resources/codex-cli/bin",
		"Applications/Codex.app/Contents/Resources",
		"Users/owner/Applications/Codex.app/Contents/Resources/codex-cli/bin",
		"Applications/ChatGPT.app/Contents/Resources",
		"Users/owner/.nvm/versions/node/v22/bin",
		"opt/homebrew/bin",
		"custom/bin",
	} {
		t.Run(layout, func(t *testing.T) {
			root := t.TempDir()
			home := filepath.Join(root, "Users", "owner")
			path := filepath.Join(root, "custom", "bin")
			dir := filepath.Join(root, layout)
			if err := os.MkdirAll(dir, 0755); err != nil {
				t.Fatal(err)
			}
			name := filepath.Join(dir, "codex")
			if runtime.GOOS == "windows" {
				name += ".exe"
			}
			parentPath := os.Getenv("PATH")
			if macCLI(home, root, path).path != "" {
				t.Fatal("found a missing executable")
			}
			if err := os.WriteFile(name, []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
				t.Fatal(err)
			}
			found := macCLI(home, root, path)
			if found.path != name || !strings.Contains(found.searchPath, dir) || !strings.Contains(found.searchPath, path) {
				t.Fatalf("wrong CLI or child PATH: %v", found)
			}
			if found != macCLI(home, root, path) || os.Getenv("PATH") != parentPath {
				t.Fatal("repeated detection changed PATH")
			}
			if runtime.GOOS != "windows" {
				if err := os.Chmod(name, 0644); err != nil || macCLI(home, root, path).path != "" {
					t.Fatal("accepted a non-executable file")
				}
			}
		})
	}
}

func TestDetectRescansAfterInstall(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("use an isolated Windows PATH to avoid installed macOS applications")
	}
	root := t.TempDir()
	src := filepath.Join(root, "login.go")
	const fixture = `package main
import ("fmt"; "os"; "strings")
func main() {
 if strings.Join(os.Args[1:], " ") != "login status" { os.Exit(2) }
 fmt.Println("Logged in using ChatGPT")
}`
	if err := os.WriteFile(src, []byte(fixture), 0600); err != nil {
		t.Fatal(err)
	}
	first, second := filepath.Join(root, "first"), filepath.Join(root, "second")
	for _, dir := range []string{first, second} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	bin := filepath.Join(first, "codex.exe")
	if out, err := exec.Command("go", "build", "-trimpath", "-o", bin, src).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	a := testClient(t, "B")
	a.db.PreferredMode = "write"
	a.acceptSync(Sync{Paired: true, Online: true})
	t.Setenv("APPDATA", root)
	check := func(dir, want string) {
		t.Helper()
		t.Setenv("PATH", dir)
		if _, err := a.action(Request{Op: "detect"}); err != nil {
			t.Fatal(err)
		}
		a.restoreMode()
		if a.currentCLI().path != want || (a.CLI == "ChatGPT 已登录") != (want != "") {
			t.Fatal("stale path or login", a.CLI)
		}
	}
	check(second, "")
	check(first, bin)
	if a.Mode != "write" {
		t.Fatal("write preference was not restored")
	}
	check(second, "")
	if a.Mode != "off" || a.db.PreferredMode != "write" {
		t.Fatal("offline state lost preference")
	}
	a.acceptSync(Sync{Paired: true, Online: true, Events: []Event{{Seq: 1, UID: "old", Kind: "task", Sender: "A"}}})
	next := filepath.Join(second, "codex.exe")
	if err := os.Rename(bin, next); err != nil {
		t.Fatal(err)
	}
	check(second, next)
	if a.Mode != "write" || len(a.queue) != 0 {
		t.Fatal("replayed old task or failed to restore")
	}
	if _, err := a.action(Request{Op: "arm", Mode: "off"}); err != nil {
		t.Fatal(err)
	}
	check(first, "")
	check(second, next)
	if a.Mode != "off" {
		t.Fatal("overrode explicit pause")
	}
}
