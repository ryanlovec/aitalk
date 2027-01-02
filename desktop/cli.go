package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// One immutable snapshot per invocation. Re-detection must not change a
// running command or extend the desktop process's PATH on each click.
type codexCLI struct {
	path, searchPath string
}

func macCLI(home, root, inherited string) codexCLI {
	dirs := []string{filepath.Join(root, "opt/homebrew/bin"), filepath.Join(root, "usr/local/bin"), filepath.Join(home, ".local/bin"), filepath.Join(home, ".npm-global/bin")}
	for _, app := range []string{"Codex.app", "ChatGPT.app"} {
		for _, base := range []string{filepath.Join(root, "Applications"), filepath.Join(home, "Applications")} {
			resources := filepath.Join(base, app, "Contents", "Resources")
			dirs = append(dirs, resources, filepath.Join(resources, "codex-cli", "bin"))
		}
	}
	nvm, _ := filepath.Glob(filepath.Join(home, ".nvm", "versions", "node", "*", "bin"))
	dirs = append(dirs, nvm...)
	dirs = append(dirs, filepath.SplitList(inherited)...)
	for _, dir := range dirs {
		if !filepath.IsAbs(dir) {
			continue
		}
		if path, err := exec.LookPath(filepath.Join(dir, "codex")); err == nil {
			return codexCLI{path: path, searchPath: strings.Join(dirs, string(os.PathListSeparator))}
		}
	}
	return codexCLI{}
}

func (c codexCLI) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, c.path, args...)
	cmd.Env = codexEnv()
	if c.searchPath != "" {
		cmd.Env = append(cmd.Env, "PATH="+c.searchPath)
	}
	prep(cmd)
	return cmd
}

func (a *App) currentCLI() codexCLI {
	a.Lock()
	defer a.Unlock()
	return a.cli
}

func (a *App) checkCLI() {
	// The startup probe and a manual check can overlap. Don't hold the app
	// lock while waiting for the login subprocess.
	a.cliCheck.Lock()
	defer a.cliCheck.Unlock()
	cli := findCLI()
	info := "未检测到 Codex CLI"
	if cli.path != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		b, err := cli.command(ctx, "login", "status").CombinedOutput()
		if err == nil && strings.Contains(strings.ToLower(string(b)), "chatgpt") {
			info = "ChatGPT 已登录"
		} else {
			info = "请执行 codex login 登录 ChatGPT"
		}
	}
	a.Lock()
	defer a.Unlock()
	a.cli, a.CLI = cli, info
	if info != "ChatGPT 已登录" {
		// Leave the saved preference alone. A successful check will restore
		// it through the normal post-sync path, without replaying old tasks.
		a.Mode, a.modeRestored = "off", false
	}
	a.signal()
}
