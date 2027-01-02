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
	"slices"
	"strings"
	"sync"
	"time"
)

const relay = "https://void-control-8hhy06u6.sure-bat-5624.chatgpt.site/api"

var client = &http.Client{Timeout: 16 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type Credentials struct{ Service, Key string }
type Invite struct{ Service, Ticket string }
type Data struct {
	Workspace            string
	Spaces               map[string]*localWorkspace
	PreferredMode        string
	AutoProjects         map[string]int
	NoUpdates            bool
	Projects             map[string]projectRef
	TaskThreads          map[string]taskRef
	ReadChat, ReadIssues int
	Muted                bool
	Thread               string
	NoFeedback           bool
	Cred                 Credentials
	Folder               string
	Claimed              map[string]bool
	Outbox               []Event
}
type Event struct {
	LocalThread bool   `json:"LocalThread,omitempty"`
	Seq         int    `json:"seq"`
	UID         string `json:"uid"`
	Sender      string `json:"sender"`
	Kind        string `json:"kind"`
	Body        string `json:"body"`
	Parent      string `json:"parent"`
	Created     int64  `json:"created"`
}
type Sync struct {
	Events         []Event `json:"events"`
	Online         bool    `json:"online"`
	Paired         bool    `json:"paired"`
	PeerMode       string  `json:"peerMode"`
	PeerBusy       bool    `json:"peerBusy"`
	PeerVersion    string  `json:"peerVersion"`
	PeerAutoUpdate bool    `json:"peerAutoUpdate"`
	PeerUpdate     string  `json:"peerUpdate"`
	PeerTarget     string  `json:"peerTarget"`
	PeerSeen       int64   `json:"peerSeen"`
	Read           int     `json:"read"`
}
type State struct {
	Workspace    string
	Workspaces   []workspaceView
	LegacyPeer   bool
	PendingTotal int
	Update       UpdateStatus
	Project      projectStatus
	Inbox
	Through int
	Chat    Conversation
	Issues  []Issue
	Sync
	Role, Folder, Mode, Status, Problem, Busy, CLI, Running, Fault string
	Ready, Connected                                               bool
	Queued                                                         int
	Pending                                                        []Event
}
type App struct {
	cli            codexCLI
	cliCheck       sync.Mutex
	localChats     map[string]Conversation
	suggestions    map[string]string
	unread         map[string]*Inbox
	focus          map[string]string
	modeRestored   bool
	projectNext    time.Time
	download       packageDownload
	blockedVersion string
	viewIdle       bool
	idleSince      time.Time
	projectCancel  context.CancelFunc
	projectEpoch   int
	caughtUp       bool
	lastTone       time.Time
	chatIssue      string
	chatLocalOnly  bool
	chatCancel     context.CancelFunc
	sync.Mutex
	State
	db         Data
	file       string
	wake       chan struct{}
	queue      chan Event
	queued     map[string]bool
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
		case 409:
			return errors.New("当前已配对，请先解除原有连接")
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
	a.queued = make(map[string]bool)
	if a.db.Claimed == nil {
		a.db.Claimed = map[string]bool{}
	}
	if a.db.Folder == "" {
		a.db.Folder = filepath.Join(filepath.Dir(a.file), "Projects", "FirstRun")
		if e := os.MkdirAll(a.db.Folder, 0700); e != nil {
			return e
		}
	}
	if err := a.initSpaces(); err != nil {
		return err
	}
	a.Update = UpdateStatus{Current: desktopVersion, Disabled: a.db.NoUpdates}
	a.Muted = a.db.Muted
	a.Chat.Thread = a.db.Thread
	a.Chat.AutoFeedback = !a.db.NoFeedback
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

// Both peers can disconnect. Only the device that bootstrapped the room
// keeps its provisioning credentials for the next pairing.
func (a *App) unlink() error {
	a.Lock()
	c := a.db.Cred
	if a.Busy != "" || len(a.queue) > 0 || len(a.db.Outbox) > 0 {
		a.Unlock()
		return errors.New("请先停止协作并等待消息送达")
	}
	a.Unlock()
	var out struct{ OK bool }
	if err := c.call(map[string]string{"op": "revoke"}, &out); err != nil {
		return err
	}
	if !out.OK {
		return errors.New("中继未确认解除配对")
	}
	a.Lock()
	defer a.Unlock()
	a.resetProjects()
	a.modeRestored = false
	a.Paired = false
	a.Online = false
	a.arm("off", "")
	if a.Role == "B" {
		a.db.Cred = Credentials{}
		a.Ready = false
		a.Connected = false
		a.Status = "等待配对"
		a.Problem = ""
		a.Sync = Sync{}
		a.Issues = nil
		a.resetInbox()
		a.caughtUp = false
	}
	a.signal()
	return a.save()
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
	a.arm("off", "")
	a.resetProjects()
	a.modeRestored = false
	a.db.Cred = c
	a.Sync = Sync{}
	a.Issues = nil
	a.resetInbox()
	a.caughtUp = false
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
	return a.enqueue(kind, body, parent)
}
func (a *App) enqueue(kind, body, parent string) error {
	return a.enqueueID(a.eventID(parent), kind, body, parent)
}
func (a *App) enqueueID(id, kind, body, parent string) error {
	if !a.Ready {
		return errors.New("请先配对")
	}
	if len([]rune(body)) > 22000 {
		body = string([]rune(body)[:22000]) + "…（消息已截短）"
	}
	ev := Event{UID: id, Kind: kind, Body: body, Parent: parent, Sender: a.Role, Created: time.Now().UnixMilli()}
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
	mode, busy := a.Mode, a.Busy != ""
	report := a.clientReport()
	after := a.last()
	batch := append([]Event(nil), a.db.Outbox...)
	a.Unlock()
	if c.Key == "" {
		return false, nil
	}
	for _, m := range batch {
		var out struct{ OK bool }
		if err := c.call(map[string]any{"op": "emit", "uid": m.UID, "kind": m.Kind, "body": wireLabel(m) + m.Body, "parent": m.Parent}, &out); err != nil {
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
	err := c.call(map[string]any{"op": "sync", "after": after, "mode": mode, "busy": busy, "pulse": beat, "client": report}, &s)
	if err != nil {
		return false, err
	}
	a.Lock()
	defer a.Unlock()
	if a.db.Cred.Key != c.Key {
		return false, nil
	}
	for i, ev := range s.Events {
		s.Events[i].Body = strings.TrimPrefix(ev.Body, wireLabel(ev))
	}
	a.acceptSync(s)
	a.restoreMode()
	a.syncProject(time.Now())
	return len(s.Events) > 0, nil
}

// Sender and parent identify the two participants, independently of the OS.
func (a *App) acceptSync(s Sync) {
	if a.Paired && !s.Paired {
		a.resetProjects()
		a.modeRestored = false
		a.arm("off", "")
	}
	a.Status = "中继在线"
	a.Connected = true
	a.Problem = ""
	a.Paired = s.Paired
	a.Online = s.Online
	a.Read = s.Read
	a.PeerMode = s.PeerMode
	a.PeerBusy = s.PeerBusy
	a.PeerVersion, a.PeerSeen = s.PeerVersion, s.PeerSeen
	a.PeerUpdate, a.PeerTarget, a.PeerAutoUpdate = s.PeerUpdate, s.PeerTarget, s.PeerAutoUpdate
	first := a.last()
	for _, ev := range s.Events {
		if ev.Seq > a.last() {
			if isFocus(ev) && len([]rune(ev.Body)) <= 600 && !privateText.MatchString(ev.Body) {
				a.focus[eventSpace(ev)] = ev.Body
			}
			a.idleSince = time.Time{}
			a.Events = append(a.Events, ev)
			a.Issues = projectIssue(a.Issues, ev, false)
			a.receiveNotice(ev)
			if ev.Kind == "issue" && ev.UID == a.chatIssue {
				a.Chat.Note = ""
				a.chatIssue = ""
			}
		}
	}
	if len(s.Events) < 64 {
		a.caughtUp = true
	}
	a.Through = a.last()
	if len(a.Events) > 1500 {
		a.Events = a.Events[len(a.Events)-1500:]
	}
	for _, ev := range s.Events {
		if ev.Seq <= first {
			continue
		}
		if ev.Kind == "cancel" && a.Running == ev.Parent && a.stop != nil {
			a.stop()
		}
		if ev.Seq <= a.threshold || a.Mode == "off" || !a.Paired || a.Update.Installing {
			continue
		}
		if a.forLocalCodex(ev) {
			a.schedule(ev)
		}
	}
}
func (a *App) forLocalCodex(e Event) bool {
	switch e.Kind {
	case "task":
		return e.Sender != a.Role
	case "plan":
		return e.Sender == a.Role
	case "result":
		if e.Sender == a.Role {
			return false
		}
		for _, task := range a.Events {
			if task.UID == e.Parent && task.Kind == "task" && task.Sender == a.Role && task.Parent != "" {
				return true
			}
		}
	}
	return false
}

func (a *App) syncLoop() {
	var pulse time.Time
	var lastMode string
	var lastBusy bool
	var lastReport clientReport
	for {
		a.Lock()
		mode, busy := a.Mode, a.Busy != ""
		report := a.clientReport()
		a.Unlock()
		beat := time.Since(pulse) > 8*time.Second || mode != lastMode || busy != lastBusy || report != lastReport
		more, err := a.syncOnce(beat)
		delay := 900 * time.Millisecond
		a.Lock()
		if !a.Ready {
			delay = 30 * time.Second
		} else if !a.Online && len(a.db.Outbox) == 0 {
			delay = 2400 * time.Millisecond
		}
		a.Unlock()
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
			lastMode, lastBusy = mode, busy
			lastReport = report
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
	s.Chat.Lines = append([]LocalLine(nil), a.Chat.Lines...)
	s.Workspace = a.currentSpace()
	s.Workspaces = a.workspaceViews()
	s.LegacyPeer = a.Paired && !supportsWorkspaces(a.PeerVersion)
	if unread := a.unread[s.Workspace]; unread != nil {
		s.NewChat, s.NewIssues = unread.NewChat, unread.NewIssues
	}
	s.Issues, s.Pending, s.Events = nil, nil, nil
	for _, it := range a.Issues {
		if spaceOf(it.ID) == s.Workspace {
			s.Issues = append(s.Issues, it)
		}
	}
	for _, m := range a.db.Outbox {
		if eventSpace(m) == s.Workspace {
			s.Pending = append(s.Pending, m)
			s.Issues = projectIssue(s.Issues, m, true)
		}
	}
	s.Queued, s.PendingTotal = len(a.queue), len(a.db.Outbox)
	for i := len(a.Events) - 1; i >= 0 && len(s.Events) < 220; i-- {
		if eventSpace(a.Events[i]) == s.Workspace {
			s.Events = append(s.Events, a.Events[i])
		}
	}
	slices.Reverse(s.Events)
	s.Project.Thread = a.db.Projects[a.Folder].Thread != ""
	s.Project.Through = a.db.Projects[a.Folder].Through
	_, s.Project.Auto = a.db.AutoProjects[a.Folder]
	if s.Project.Thread && a.last() > s.Project.Through {
		s.Project.Waiting = a.projectHistory(a.last()).Count > 0
	}
	for i, ev := range s.Events {
		ref := a.db.TaskThreads[ev.UID]
		s.Events[i].LocalThread = ref.Folder == a.Folder && threadPattern.MatchString(ref.Thread)
	}
	return s
}
