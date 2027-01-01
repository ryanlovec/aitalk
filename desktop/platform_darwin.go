package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func seal(b []byte) ([]byte, error) {
	// Stored in an owner-only file in Application Support.
	return b, nil
}
func unseal(b []byte) ([]byte, error) { return b, nil }
func findCLI() string {
	home, _ := os.UserHomeDir()
	opt, _ := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin"))
	dirs := append([]string{"/opt/homebrew/bin", "/usr/local/bin", filepath.Join(home, ".local/bin"), filepath.Join(home, ".npm-global/bin"), "/Applications/Codex.app/Contents/Resources", filepath.Join(home, "Applications/Codex.app/Contents/Resources"), "/Applications/ChatGPT.app/Contents/Resources"}, opt...)
	os.Setenv("PATH", strings.Join(dirs, ":")+":"+os.Getenv("PATH"))
	p, _ := exec.LookPath("codex")
	return p
}
func prep(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return os.ErrProcessDone
	}
}
func openRepository(url string) error {
	return exec.Command("/usr/bin/open", url).Run()
}

func openWindow(url string) {
	if _, err := os.Stat("/Applications/Google Chrome.app"); err == nil {
		if exec.Command("/usr/bin/open", "-na", "Google Chrome", "--args", "--app="+url, "--window-size=1150,780").Run() == nil {
			return
		}
	}
	exec.Command("/usr/bin/open", url).Start()
}
func alert(s string) {
	exec.Command("/usr/bin/osascript", "-e", `on run argv
display alert "VOID Control" message (item 1 of argv)
end run`, s).Run()
}
