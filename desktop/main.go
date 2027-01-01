package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed index.html
var ui []byte
var buildRole string

type Request struct {
	Op, Body, Kind, Parent, Folder, Mode string
	Workspace, Target                    string
	Through                              int
	Idle                                 bool
}

func (a *App) action(x Request) (any, error) {
	a.Lock()
	installing := a.Update.Installing
	a.Unlock()
	if installing && x.Op != "state" && x.Op != "peek" && x.Op != "layout" && x.Op != "updateStatus" {
		return nil, errors.New("正在安装新版，请稍候")
	}
	switch x.Op {
	case "checkUpdate", "autoUpdate", "installUpdate":
		return a.updateAction(x)
	case "updateStatus":
		a.Lock()
		defer a.Unlock()
		return a.Update, nil
	case "selectWorkspace", "openRepository", "bindSource", "shareFocus":
		return a.workspaceAction(x)
	case "projectPreview", "projectContinue", "openProject", "openTask", "autoProject":
		return a.projectAction(x)
	case "state":
		return a.snapshot(), nil
	case "invite":
		if a.Role == "A" {
			t, e := a.invite()
			return map[string]string{"code": t}, e
		}
	case "join":
		if a.Role == "B" {
			return true, a.join(x.Body)
		}
	case "revoke":
		return true, a.unlink()
	case "detect":
		a.checkCLI()
		return true, nil
	case "arm":
		a.Lock()
		defer a.Unlock()
		if err := a.requireSpace(x.Workspace); err != nil {
			return nil, err
		}
		if err := a.arm(x.Mode, x.Folder); err != nil {
			return nil, err
		}
		a.modeRestored = true
		a.db.PreferredMode = x.Mode
		a.Fault = ""
		return true, a.save()
	case "send":
		if strings.TrimSpace(x.Body) == "" || len([]rune(x.Body)) > 12000 {
			return nil, errors.New("请输入 1 到 12000 个字符")
		}
		if x.Kind == "chat" || x.Kind == "task" || x.Kind == "plan" {
			a.Lock()
			defer a.Unlock()
			if err := a.requireSpace(x.Workspace); err != nil {
				return nil, err
			}
			if !a.Paired {
				return nil, errors.New("请先连接另一台设备")
			}
			if x.Kind == "plan" && a.Mode == "off" {
				return nil, errors.New("请先在协作设置里启用本机 Codex")
			}
			if a.currentSpace() == liveSpace && x.Kind != "chat" && !supportsWorkspaces(a.PeerVersion) {
				return nil, errors.New("对方需升级到 0.9.0 才能执行直播任务。可先选择仅群聊")
			}
			return true, a.enqueue(x.Kind, x.Body, "")
		}
	case "accept", "decline", "cancel":
		a.Lock()
		defer a.Unlock()
		var t Event
		for _, m := range a.Events {
			if m.UID == x.Parent && m.Kind == "task" && eventSpace(m) == a.currentSpace() {
				t = m
			}
		}
		if t.UID == "" {
			return nil, errors.New("任务不存在")
		}
		if !a.Paired || a.finished(t.UID) {
			return nil, errors.New("设备未配对或协作已结束")
		}
		if x.Op == "cancel" && t.Sender == a.Role {
			return true, a.enqueue("cancel", "已请求取消任务", x.Parent)
		}
		if x.Op == "decline" && t.Sender != a.Role && !a.closed(t) && !a.claimed(t.UID) {
			return true, a.enqueue("decline", "对方已拒绝此任务", x.Parent)
		}
		if x.Op == "accept" && t.Sender != a.Role && a.Mode != "off" {
			return true, a.schedule(t)
		}
		return nil, errors.New("请检查本机协作设置和任务归属")
	}
	if x.Op == "quit" {
		a.Lock()
		if a.projectCancel != nil {
			a.projectCancel()
		}
		if a.chatCancel != nil {
			a.chatCancel()
		}
		if a.stop != nil {
			a.stop()
		}
		a.Unlock()
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
		return true, nil
	}
	return a.localAction(x)
}
func serve() error {
	role := buildRole
	if role == "" {
		role = "A"
		if runtime.GOOS == "darwin" {
			role = "B"
		}
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	dir = filepath.Join(dir, "VOID Control", role)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	app := &App{file: filepath.Join(dir, "local.dat"), wake: make(chan struct{}, 1), queue: make(chan Event, 12)}
	app.Role = role
	app.CLI = "正在检测"
	if err = app.load(); err != nil {
		return err
	}
	if len(os.Args) == 4 && os.Args[1] == "--handoff" {
		if err = awaitHandoff(os.Args[2], os.Args[3]); err != nil {
			return err
		}
	}
	updateNow := len(os.Args) == 2 && os.Args[1] == "--update"
	if len(os.Args) == 2 && os.Args[1] == "--provision" && role == "A" {
		var c Credentials
		if json.NewDecoder(os.Stdin).Decode(&c) != nil || len(c.Service) < 10 || len(c.Key) < 25 {
			return errors.New("无法初始化")
		}
		app.db.Cred = c
		return app.save()
	}
	addr := "127.0.0.1:47186"
	if role == "B" {
		addr = "127.0.0.1:47187"
	}
	origin := "http://" + addr
	listener, e := net.Listen("tcp4", addr)
	if e != nil {
		test := http.Client{Timeout: time.Second}
		r, err := test.Get(origin + "/")
		if err == nil && r.Header.Get("X-Void-Panel") == role {
			r.Body.Close()
			if updateNow {
				return requestUpdate(origin)
			}
			expandExisting(origin)
			return nil
		}
		return errors.New("本地端口已占用，请关闭占用端口的程序后重试")
	}
	cliPath = findCLI()
	go app.checkCLI()
	go app.worker()
	go app.syncLoop()
	if updateNow {
		app.checkUpdate(true)
	}
	go app.updateLoop()
	var mux http.ServeMux
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Host != addr {
			w.WriteHeader(403)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:;style-src 'unsafe-inline';script-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none';form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Void-Panel", role)
		if r.URL.Path == "/" && r.Method == "GET" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Write(ui)
			return
		}
		if r.URL.Path != "/local" || r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("X-Void-Control") != "1" {
			w.WriteHeader(403)
			return
		}
		var x Request
		if json.NewDecoder(io.LimitReader(r.Body, 131072)).Decode(&x) != nil {
			w.WriteHeader(400)
			return
		}
		val, err := app.action(x)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			val = map[string]string{"error": err.Error()}
		}
		json.NewEncoder(w).Encode(val)
	})

	svc := &http.Server{Handler: &mux, ReadHeaderTimeout: 4 * time.Second}
	if os.Getenv("VC_NO_WINDOW") == "1" {
		return svc.Serve(listener)
	}
	go func() {
		if e := svc.Serve(listener); e != nil && e != http.ErrServerClosed {
			alert("本机界面启动失败")
			os.Exit(1)
		}
	}()
	if !runIsland(origin, dir) {
		openWindow(origin)
		select {}
	}
	return nil
}
func main() {
	if err := serve(); err != nil {
		if len(os.Args) == 1 {
			alert(err.Error())
		}
		os.Exit(1)
	}
}
