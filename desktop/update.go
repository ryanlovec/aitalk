package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const desktopVersion = "0.9.0"
const publisherKey = "sdlxRYe19lx64kPSb2Fdd6079wXPGOveer9MixnvmoQ="
const updateBase = "https://raw.githubusercontent.com/ryanlovec/aitalk/main/release/"
const maxArchive = 40 << 20

func requestUpdate(origin string) error {
	req, err := http.NewRequest(http.MethodPost, origin+"/local", strings.NewReader(`{"op":"checkUpdate"}`))
	if err != nil {
		return err
	}
	req.Header.Set("Origin", origin)
	req.Header.Set("X-Void-Control", "1")
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var ok bool
	if resp.StatusCode != 200 || json.NewDecoder(resp.Body).Decode(&ok) != nil || !ok {
		return errors.New("更新检查未能启动")
	}
	return nil
}

type releaseIndex struct {
	Version   string `json:"version"`
	Windows   string `json:"windows"`
	Darwin    string `json:"darwin"`
	Signature string `json:"signature"`
}
type UpdateStatus struct {
	Current, Available, Message           string
	Disabled, Checking, Ready, Installing bool
	Failed                                bool
	Checked                               int64
}
type packageDownload struct {
	index releaseIndex
	data  []byte
}

func versionNumbers(v string) ([3]int, error) {
	var n [3]int
	pieces := strings.Split(v, ".")
	invalid := errors.New("无效版本号")
	if len(pieces) != 3 {
		return n, invalid
	}
	for i, s := range pieces {
		x, err := strconv.Atoi(s)
		if err != nil || x < 0 || x > 999999 || strconv.Itoa(x) != s {
			return n, invalid
		}
		n[i] = x
	}
	return n, nil
}
func newer(v, current string) bool {
	a, e := versionNumbers(v)
	b, f := versionNumbers(current)
	if e != nil || f != nil {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return a[i] > b[i]
		}
	}
	return false
}
func publisher() ed25519.PublicKey {
	b, _ := base64.StdEncoding.DecodeString(publisherKey)
	return b
}
func verified(key ed25519.PublicKey, signature string, data []byte) bool {
	sig, err := base64.StdEncoding.DecodeString(signature)
	return err == nil && len(key) == ed25519.PublicKeySize && ed25519.Verify(key, data, sig)
}
func (r releaseIndex) valid(key ed25519.PublicKey) bool {
	if _, e := versionNumbers(r.Version); e != nil {
		return false
	}
	payload := fmt.Sprintf("VOID Control update\n%s\n%s\n%s\n", r.Version, r.Windows, r.Darwin)
	return verified(key, r.Signature, []byte(payload))
}
func archiveName(platform string) string {
	switch platform {
	case "windows":
		return "VOID-Control-Windows-x64.zip"
	case "darwin":
		return "VOID-Control-Mac-AppleSilicon.zip"
	}
	return ""
}
func (p packageDownload) valid(key ed25519.PublicKey, platform string) bool {
	if !p.index.valid(key) || archiveName(platform) == "" || len(p.data) == 0 || len(p.data) > maxArchive {
		return false
	}
	sig := p.index.Windows
	if platform == "darwin" {
		sig = p.index.Darwin
	}
	prefix := fmt.Sprintf("VOID Control package\n%s\n%s\n", p.index.Version, platform)
	return verified(key, sig, append([]byte(prefix), p.data...))
}

// Only the fixed GitHub repository is contacted. No relay headers, machine
// paths, local conversations, redirects or remote command strings are used.
func releaseFile(ctx context.Context, name, cache string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, updateBase+name+"?version="+cache, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Cache-Control", "no-cache")
	hc := &http.Client{Timeout: 65 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, errors.New("无法连接 GitHub，稍后会重试")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("GitHub 返回 %d，暂时无法更新", resp.StatusCode)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || int64(len(b)) > limit {
		return nil, errors.New("下载未完成或文件过大")
	}
	return b, nil
}
func fetchRelease(ctx context.Context, key ed25519.PublicKey, current, platform string, get func(context.Context, string, string, int64) ([]byte, error)) (packageDownload, error) {
	var p packageDownload
	raw, err := get(ctx, "latest.json", strconv.FormatInt(time.Now().Unix()/60, 10), 8192)
	if err != nil {
		return p, err
	}
	if json.Unmarshal(raw, &p.index) != nil || !p.index.valid(key) {
		return p, errors.New("更新清单签名异常，已保留当前版本")
	}
	if !newer(p.index.Version, current) {
		return p, nil
	}
	name := archiveName(platform)
	if name == "" {
		return p, errors.New("当前平台不支持更新")
	}
	p.data, err = get(ctx, name, p.index.Version, maxArchive)
	if err != nil {
		return p, err
	}
	if !p.valid(key, platform) {
		return packageDownload{}, errors.New("安装包与发布签名不符，已取消安装")
	}
	return p, nil
}

// Keep checking while a draft or an active task delays installation. Only
// fetch an archive that supersedes the one we have already verified.
func (a *App) releaseFloor(manual bool) string {
	if a.Update.Ready && newer(a.Update.Available, desktopVersion) {
		return a.Update.Available
	}
	if !manual && a.blockedVersion != "" {
		return a.blockedVersion
	}
	return desktopVersion
}

func (a *App) checkUpdate(manual bool) {
	a.Lock()
	u := &a.Update
	if u.Checking || u.Installing || (!manual && u.Disabled) {
		a.Unlock()
		return
	}
	// Don't keep prompting the OS for a blocked build. Continue polling for
	// a later release, or retry on an explicit local check.
	current := a.releaseFloor(manual)
	previousMessage := u.Message
	a.idleSince = time.Time{}
	u.Checking = true
	u.Message = "正在检查 GitHub 更新"
	a.signal()
	a.Unlock()
	go func() {
		p, err := fetchRelease(context.Background(), publisher(), current, runtime.GOOS, releaseFile)
		a.Lock()
		defer a.Unlock()
		defer a.signal()
		a.finishUpdateCheck(p, err, manual, previousMessage)
	}()
}

func (a *App) finishUpdateCheck(p packageDownload, err error, manual bool, previousMessage string) {
	u := &a.Update
	u.Checking = false
	u.Checked = time.Now().UnixMilli()
	if u.Ready && (err != nil || len(p.data) == 0 || !newer(p.index.Version, u.Available)) {
		u.Message = previousMessage
		return
	}
	if err != nil {
		u.Failed = true
		u.Message = err.Error()
		return
	}
	if !manual && a.blockedVersion != "" && len(p.data) == 0 {
		u.Message = previousMessage
		return
	}
	u.Failed = false
	a.blockedVersion = ""
	if len(p.data) == 0 {
		u.Available = ""
		u.Message = "当前已是最新版本"
		return
	}
	a.download = p
	u.Available = p.index.Version
	u.Ready = true
	u.Message = "新版已验证，空闲时安装"
}
func (a *App) updateAction(x Request) (any, error) {
	if x.Op == "checkUpdate" {
		a.checkUpdate(true)
		return true, nil
	}
	a.Lock()
	defer a.Unlock()
	if a.Update.Installing {
		return nil, errors.New("更新正在安装")
	}
	switch x.Op {
	case "autoUpdate":
		if x.Mode != "off" && x.Mode != "on" {
			return nil, errors.New("无效的更新设置")
		}
		a.db.NoUpdates = x.Mode == "off"
		a.Update.Disabled = a.db.NoUpdates
		a.idleSince = time.Time{}
		if !a.Update.Disabled {
			a.Update.Checked = 0
		}
		a.signal()
		return true, a.save()
	case "installUpdate":
		if a.Update.Checking || !a.Update.Ready || (a.Update.Disabled && x.Mode != "manual") {
			return nil, errors.New("更新未就绪或自动安装已关闭")
		}
		if !a.idleForUpdate() {
			return nil, errors.New("任务或消息处理完成后才能安装")
		}
		if x.Mode != "manual" && (!a.canAutoInstall() || a.idleSince.IsZero() || time.Since(a.idleSince) < updateQuietPeriod) {
			return nil, errors.New("有草稿或正在使用，请等待窗口空闲")
		}
		p := a.download
		a.Update.Installing = true
		a.Update.Message = "正在安装已验证的新版"
		a.signal()
		go a.install(p)
		return true, nil
	}
	return nil, errors.New("未知更新操作")
}
func (a *App) idleForUpdate() bool {
	return a.Busy == "" && !a.Chat.Working && !a.Project.Working && len(a.queue) == 0 && len(a.db.Outbox) == 0 && !(a.Online && a.PeerBusy)
}

func extractRelease(b []byte, platform, stage string) error {
	z, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return errors.New("无法读取安装包")
	}
	allowed := map[string]os.FileMode{"VOID-Control.exe": 0755}
	if platform == "darwin" {
		allowed = map[string]os.FileMode{"VOID Control.app/Contents/Info.plist": 0644, "VOID Control.app/Contents/MacOS/void-control": 0755}
	}
	for _, file := range z.File {
		if file.Name == "Third Party Notices.txt" || file.Name == "先读我.txt" {
			continue
		}
		perm, ok := allowed[file.Name]
		if !ok || !file.Mode().IsRegular() || file.UncompressedSize64 > 80<<20 || file.UncompressedSize64 == 0 {
			return errors.New("安装包目录异常")
		}
		delete(allowed, file.Name)
		name := filepath.Join(stage, filepath.FromSlash(file.Name))
		if err = os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			return err
		}
		src, err := file.Open()
		if err != nil {
			return err
		}
		dst, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, perm)
		if err != nil {
			src.Close()
			return err
		}
		written, err := io.Copy(dst, io.LimitReader(src, 80<<20+1))
		src.Close()
		closed := dst.Close()
		if err != nil || closed != nil || uint64(written) != file.UncompressedSize64 {
			return errors.New("解压未完成")
		}
	}
	if len(allowed) != 0 {
		return errors.New("安装包缺少程序文件")
	}
	return nil
}
