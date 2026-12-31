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

type Request struct{ Op, Body, Kind, Parent, Folder, Mode string }

func (a *App) action(x Request) (any, error) {
	switch x.Op {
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
		if a.Role == "A" {
			a.Lock()
			c := a.db.Cred
			a.Unlock()
			var b any
			return true, c.call(map[string]string{"op": "revoke"}, &b)
		}
	case "detect":
		a.checkCLI()
		return true, nil
	case "arm":
		a.Lock()
		defer a.Unlock()
		return true, a.arm(x.Mode, x.Folder)
	case "send":
		if strings.TrimSpace(x.Body) == "" || len([]rune(x.Body)) > 12000 {
			return nil, errors.New("请输入 1 到 12000 个字符")
		}
		if x.Kind == "chat" || a.Role == "A" && x.Kind == "task" {
			return true, a.emit(x.Kind, x.Body, "")
		}
		if x.Kind == "plan" && a.Role == "A" {
			a.Lock()
			enabled := a.Mode != "off"
			a.Unlock()
			if !enabled {
				return nil, errors.New("请先在设备设置里启用指挥端")
			}
			if e := a.emit("plan", x.Body, ""); e != nil {
				return nil, e
			}
			return true, nil
		}
	case "accept", "decline", "cancel":
		a.Lock()
		var t Event
		for _, m := range a.Events {
			if m.UID == x.Parent && m.Kind == "task" {
				t = m
			}
		}
		if t.UID == "" {
			a.Unlock()
			return nil, errors.New("任务不存在")
		}
		if x.Op == "cancel" && a.Role == "A" {
			a.Unlock()
			return true, a.emit("cancel", "已请求取消任务", x.Parent)
		}
		if x.Op == "decline" && a.Role == "B" {
			a.Unlock()
			return true, a.emit("decline", "开发端拒绝了此任务", x.Parent)
		}
		if x.Op == "accept" && a.Role == "B" && a.Mode != "off" {
			err := a.schedule(t)
			a.Unlock()
			return true, err
		}
		a.Unlock()
		return nil, errors.New("请在本机启用 Codex 接单")
	}
	if x.Op == "quit" {
		a.Lock()
		if a.stop != nil {
			a.stop()
		}
		a.Unlock()
		go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()
		return true, nil
	}
	return nil, errors.New("操作不可用")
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
			openWindow(origin)
			return nil
		}
		return errors.New("本地端口已占用，请关闭占用端口的程序后重试")
	}
	cliPath = findCLI()
	go app.checkCLI()
	go app.worker()
	go app.syncLoop()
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
	if os.Getenv("VC_NO_WINDOW") != "1" {
		go openWindow(origin)
	}
	svc := &http.Server{Handler: &mux, ReadHeaderTimeout: 4 * time.Second}
	return svc.Serve(listener)
}
func main() {
	if err := serve(); err != nil {
		if len(os.Args) == 1 {
			alert(err.Error())
		}
		os.Exit(1)
	}
}
