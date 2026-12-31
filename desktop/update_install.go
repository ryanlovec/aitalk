package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// The replacement proves it can start and load the existing configuration.
// It waits for the previous instance to exit before opening the loopback UI.
func awaitHandoff(port, ticket string) error {
	n, err := strconv.Atoi(port)
	if err != nil || n < 1024 || n > 65535 || !threadPattern.MatchString(ticket) {
		return errors.New("无效更新请求")
	}
	c, err := net.DialTimeout("tcp4", "127.0.0.1:"+port, 4*time.Second)
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(25 * time.Second))
	if _, err = fmt.Fprintln(c, ticket, desktopVersion); err != nil {
		return err
	}
	line, err := bufio.NewReader(c).ReadString('\n')
	if err != nil || line != "ready\n" {
		return errors.New("未接收升级确认")
	}
	time.Sleep(550 * time.Millisecond)
	return nil
}
func launchReplacement(path, version string) error {
	l, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		return err
	}
	defer l.Close()
	ticket := randomID()
	args := []string{"--handoff", strconv.Itoa(l.Addr().(*net.TCPAddr).Port), ticket}
	cmd := exec.Command(path, args...)
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("/usr/bin/open", append([]string{"-n", path, "--args"}, args...)...)
	}
	if err = cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	l.SetDeadline(time.Now().Add(30 * time.Second))
	c, err := l.AcceptTCP()
	if err != nil {
		return err
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(4 * time.Second))
	msg, err := bufio.NewReader(io.LimitReader(c, 256)).ReadString('\n')
	if err != nil || msg != ticket+" "+version+"\n" {
		return errors.New("新版未通过启动检查")
	}
	_, err = c.Write([]byte("ready\n"))
	return err
}
func installationPath(exe, platform string) (string, error) {
	exe = filepath.Clean(exe)
	if platform == "windows" && strings.EqualFold(filepath.Base(exe), "VOID-Control.exe") {
		return exe, nil
	}
	if platform == "darwin" {
		app := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
		if filepath.Base(app) == "VOID Control.app" && exe == filepath.Join(app, "Contents", "MacOS", "void-control") && !strings.Contains(exe, "/AppTranslocation/") {
			return app, nil
		}
	}
	return "", errors.New("请先将应用以原文件名安装到可写目录")
}

// Both renames are on one filesystem. Never overwrite an existing backup.
// The old executable can still be in use on Windows, so keep the last copy.
func replaceInstallation(target, stage, version string, launch func(string, string) error) error {
	old := filepath.Join(stage, "previous")
	next := filepath.Join(stage, filepath.Base(target))
	if _, err := os.Lstat(old); !os.IsNotExist(err) {
		return errors.New("备份目录不可用")
	}
	if err := os.Rename(target, old); err != nil {
		return errors.New("安装目录不可写，请手动更新")
	}
	if err := os.Rename(next, target); err != nil {
		if os.Rename(old, target) != nil {
			return errors.New("恢复失败，请从更新备份目录恢复旧版")
		}
		return errors.New("新版文件无法就位，已恢复旧版")
	}
	if err := launch(target, version); err != nil {
		if os.Rename(target, next) != nil || os.Rename(old, target) != nil {
			return errors.New("恢复失败，请从更新备份目录恢复旧版")
		}
		return errors.New("系统未启动新版，已恢复旧版。请在系统中核实安装权限")
	}
	return nil
}
func installVerified(p packageDownload) error {
	if !newer(p.index.Version, desktopVersion) || !p.valid(publisher(), runtime.GOOS) {
		return errors.New("未通过更新签名检查")
	}
	exe, err := os.Executable()
	if err != nil {
		return errors.New("未找到当前应用")
	}
	target, err := installationPath(exe, runtime.GOOS)
	if err != nil {
		return err
	}
	stage, err := os.MkdirTemp(filepath.Dir(target), ".void-control-update-")
	if err != nil {
		return errors.New("当前目录不可写，请移动应用后重试")
	}
	// Clean up only this fresh stage on failure, never the previous installation.
	defer func() {
		if _, err := os.Lstat(filepath.Join(stage, "previous")); os.IsNotExist(err) {
			_ = os.RemoveAll(stage)
		}
	}()
	if err = extractRelease(p.data, runtime.GOOS, stage); err != nil {
		return errors.New("无法解压已验证的安装包")
	}
	if err = markDownload(filepath.Join(stage, filepath.Base(target))); err != nil {
		return errors.New("无法标记下载来源，请从 GitHub 手动更新")
	}
	return replaceInstallation(target, stage, p.index.Version, launchReplacement)
}
func (a *App) install(p packageDownload) {
	if err := installVerified(p); err != nil {
		a.Lock()
		a.Update.Installing = false
		a.Update.Ready = false
		a.Update.Message = err.Error()
		a.Update.Failed = true
		a.blockedVersion = p.index.Version
		a.Update.Available = ""
		a.idleSince = time.Time{}
		a.download = packageDownload{}
		a.signal()
		a.Unlock()
		return
	}
	os.Exit(0)
}
