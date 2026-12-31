package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const relay = "https://void-control-8hhy06u6.sure-bat-5624.chatgpt.site/api"

var client = &http.Client{Timeout: 16 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type Credentials struct{ Service, Key string }
type Invite struct{ Service, Ticket string }
type Data struct {
	Cred    Credentials
	Folder  string
	Claimed map[string]bool
	Outbox  []Event
}
type Event struct {
	Seq     int    `json:"seq"`
	UID     string `json:"uid"`
	Sender  string `json:"sender"`
	Kind    string `json:"kind"`
	Body    string `json:"body"`
	Parent  string `json:"parent"`
	Created int64  `json:"created"`
}
type Sync struct {
	Events   []Event `json:"events"`
	Online   bool    `json:"online"`
	Paired   bool    `json:"paired"`
	PeerMode string  `json:"peerMode"`
	Read     int     `json:"read"`
}
type State struct {
	Sync
	Role, Folder, Mode, Status, Problem, Busy, CLI, Running, Fault string
	Ready, Connected                                               bool
	Queued                                                         int
	Pending                                                        []Event
}
type App struct {
	sync.Mutex
	State
	db         Data
	file       string
	wake       chan struct{}
	queue      chan Event
	stop       context.CancelFunc
	generation int
	threshold  int
}

func randomID() string { return rand.Text() + rand.Text() }
func (c Credentials) call(payload any, result any) error {
	data, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", relay, bytes.NewReader(data))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("OAI-Sites-Authorization", "Bearer "+c.Service)
	req.Header.Set("X-Device-Key", c.Key)
	r, err := client.Do(req)
	if err != nil {
		return errors.New("无法连接私有站点，请检查网络或代理")
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		switch r.StatusCode {
		case 410:
			return errors.New("配对码过期或已使用，请重新生成")
		case 401, 403, 302, 307:
			return errors.New("设备未授权，检查配对或重新连接")
		default:
			return fmt.Errorf("中继返回 %d，请稍后重试", r.StatusCode)
		}
	}
	if err = json.NewDecoder(io.LimitReader(r.Body, 16<<20)).Decode(result); err != nil {
		return errors.New("中继响应异常，请检查站点或网络")
	}
	return nil
}
func (a *App) save() error {
	raw, err := json.Marshal(a.db)
	if err != nil {
		return err
	}
	raw, err = seal(raw)
	if err != nil {
		return err
	}
	if err = os.WriteFile(a.file+".tmp", raw, 0600); err == nil {
		err = os.Rename(a.file+".tmp", a.file)
	}
	if err != nil {
		a.Fault = "本机状态保存失败，请检查用户目录权限和磁盘空间"
	}
	return err
}
func (a *App) load() error {
	if raw, err := os.ReadFile(a.file); err == nil {
		data, e := unseal(raw)
		if e != nil {
			return e
		}
		if e = json.Unmarshal(data, &a.db); e != nil {
			return e
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if a.db.Claimed == nil {
		a.db.Claimed = map[string]bool{}
	}
	if a.db.Folder == "" {
		a.db.Folder = filepath.Join(filepath.Dir(a.file), "Projects", "FirstRun")
		if e := os.MkdirAll(a.db.Folder, 0700); e != nil {
			return e
		}
	}
	a.Folder = a.db.Folder
	a.Mode = "off"
	a.Ready = a.db.Cred.Key != ""
	a.Status = "等待配对"
	if a.Ready {
		a.Status = "正在连接"
	}
	return nil
}
func (a *App) invite() (string, error) {
	a.Lock()
	c := a.db.Cred
	a.Unlock()
	var x struct{ Ticket string }
	if err := c.call(map[string]any{"op": "invite"}, &x); err != nil {
		return "", err
	}
	raw, _ := json.Marshal(Invite{c.Service, x.Ticket})
	return "VC1." + base64.RawURLEncoding.EncodeToString(raw), nil
}
func (a *App) join(code string) error {
	var t Invite
	data, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(strings.TrimSpace(code), "VC1."))
	if err != nil || json.Unmarshal(data, &t) != nil || t.Service == "" || t.Ticket == "" {
		return errors.New("请输入 Windows 端复制的完整配对码")
	}
	c := Credentials{t.Service, randomID()}
	var out struct{ OK bool }
	if err = c.call(map[string]string{"op": "join", "ticket": t.Ticket}, &out); err != nil {
		return err
	}
	if !out.OK {
		return errors.New("连接未确认")
	}
	a.Lock()
	defer a.Unlock()
	a.db.Cred = c
	a.Ready = true
	a.Status = "正在连接"
	a.Problem = ""
	a.signal()
	return a.save()
}
func (a *App) signal() {
	select {
	case a.wake <- struct{}{}:
	default:
	}
}
func (a *App) emit(kind, body, parent string) error {
	a.Lock()
	defer a.Unlock()
	if !a.Ready {
		return errors.New("请先配对")
	}
	if len([]rune(body)) > 22000 {
		body = string([]rune(body)[:22000]) + "…（消息已截短）"
	}
	ev := Event{UID: randomID(), Kind: kind, Body: body, Parent: parent, Sender: a.Role, Created: time.Now().UnixMilli()}
	a.db.Outbox = append(a.db.Outbox, ev)
	if err := a.save(); err != nil {
		a.db.Outbox = a.db.Outbox[:len(a.db.Outbox)-1]
		return err
	}
	a.signal()
	return nil
}
func (a *App) last() int {
	if len(a.Events) == 0 {
		return 0
	}
	return a.Events[len(a.Events)-1].Seq
}
func (a *App) syncOnce(beat bool) (bool, error) {
	a.Lock()
	c := a.db.Cred
	mode := a.Mode
	after := a.last()
	batch := append([]Event(nil), a.db.Outbox...)
	a.Unlock()
	if c.Key == "" {
		return false, nil
	}
	for _, m := range batch {
		var out struct{ OK bool }
		if err := c.call(map[string]any{"op": "emit", "uid": m.UID, "kind": m.Kind, "body": m.Body, "parent": m.Parent}, &out); err != nil {
			return false, err
		}
		if !out.OK {
			return false, errors.New("发送未确认")
		}
		a.Lock()
		a.db.Outbox = a.db.Outbox[1:]
		a.save()
		a.Unlock()
	}
	var s Sync
	err := c.call(map[string]any{"op": "sync", "after": after, "mode": mode, "pulse": beat}, &s)
	if err != nil {
		return false, err
	}
	a.Lock()
	defer a.Unlock()
	if a.db.Cred.Key != c.Key {
		return false, nil
	}
	a.Status = "中继在线"
	a.Connected = true
	a.Problem = ""
	a.Paired = s.Paired
	a.Online = s.Online
	a.Read = s.Read
	a.PeerMode = s.PeerMode
	for _, ev := range s.Events {
		if ev.Seq > a.last() {
			a.Events = append(a.Events, ev)
		}
	}
	if len(a.Events) > 1500 {
		a.Events = a.Events[len(a.Events)-1500:]
	}
	for _, ev := range s.Events {
		if ev.Kind == "cancel" && a.Running == ev.Parent && a.stop != nil {
			a.stop()
		}
		if ev.Seq <= a.threshold || a.Mode == "off" {
			continue
		}
		if a.Role == "B" && ev.Kind == "task" {
			a.schedule(ev)
		}
		if a.Role == "A" && ev.Kind == "plan" {
			a.schedule(ev)
		}
		if a.Role == "A" && ev.Kind == "result" {
			for _, t := range a.Events {
				if t.UID == ev.Parent && t.Parent != "" {
					a.schedule(ev)
					break
				}
			}
		}
	}
	return len(s.Events) > 0, nil
}
func (a *App) syncLoop() {
	var pulse time.Time
	for {
		beat := time.Since(pulse) > 8*time.Second
		more, err := a.syncOnce(beat)
		delay := 900 * time.Millisecond
		if err != nil {
			a.Lock()
			a.Connected = false
			a.Online = false
			a.Status = "正在重连"
			a.Problem = err.Error()
			a.Unlock()
			delay = 4 * time.Second
		} else if more {
			pulse = time.Time{}
			delay = 30 * time.Millisecond
		} else if beat {
			pulse = time.Now()
		}
		select {
		case <-a.wake:
		case <-time.After(delay):
		}
	}
}
func (a *App) snapshot() State {
	a.Lock()
	defer a.Unlock()
	s := a.State
	s.Queued = len(a.queue)
	s.Pending = append([]Event(nil), a.db.Outbox...)
	if len(s.Events) > 220 {
		s.Events = s.Events[len(s.Events)-220:]
	}
	s.Events = append([]Event(nil), s.Events...)
	return s
}
