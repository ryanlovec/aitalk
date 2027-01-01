package main

import (
	"encoding/base64"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func testClient(t *testing.T, role string) *App {
	a := &App{file: filepath.Join(t.TempDir(), "test.dat"), wake: make(chan struct{}, 1), queue: make(chan Event, 12)}
	a.Role = role
	if e := a.load(); e != nil {
		t.Fatal(e)
	}
	a.Muted = true
	return a
}
func TestQueueBeforeStart(t *testing.T) {
	for _, scenario := range []string{"save", "pause", "restart", "decline"} {
		t.Run(scenario, func(t *testing.T) {
			a := testClient(t, "B")
			a.CLI = "ChatGPT 已登录"
			a.Ready = true
			a.acceptSync(Sync{Paired: true})
			if err := a.arm("write", a.Folder); err != nil {
				t.Fatal(err)
			}
			req := Event{UID: randomID(), Seq: 1, Sender: "A", Kind: "task", Body: "test"}
			batch := Sync{Paired: true, Events: []Event{req}}
			if scenario == "decline" {
				if err := a.arm("off", ""); err != nil {
					t.Fatal(err)
				}
				a.acceptSync(batch)
				if _, err := a.action(Request{Op: "decline", Parent: req.UID}); err != nil {
					t.Fatal(err)
				}
				if err := a.arm("read", a.Folder); err != nil {
					t.Fatal(err)
				}
				if _, err := a.action(Request{Op: "accept", Parent: req.UID}); err == nil {
					t.Fatal("declined task was accepted before delivery")
				}
				return
			}
			a.acceptSync(batch)
			if len(a.queue) != 1 {
				t.Fatal("expected a queued task")
			}
			switch scenario {
			case "save":
				before := a.generation
				if _, err := a.action(Request{Op: "arm", Mode: "write", Folder: a.Folder}); err != nil {
					t.Fatal(err)
				}
				if before != a.generation {
					t.Fatal("saving unchanged permissions discarded queued tasks")
				}
				return
			case "pause":
				if err := a.arm("off", ""); err != nil {
					t.Fatal(err)
				}
				close(a.queue)
				a.worker()
				a.queue = make(chan Event, 12)
			case "restart":
				again := testClient(t, "B")
				again.file = a.file
				if err := again.load(); err != nil {
					t.Fatal(err)
				}
				again.CLI = a.CLI
				again.Ready = true
				again.acceptSync(batch)
				a = again
			}
			if err := a.arm("read", a.Folder); err != nil {
				t.Fatal(err)
			}
			a.acceptSync(batch)
			if len(a.queue) != 0 || len(a.db.Outbox) != 0 {
				t.Fatal("old task executed automatically")
			}
			if _, err := a.action(Request{Op: "accept", Parent: req.UID}); err != nil {
				t.Fatal("unstarted task cannot be accepted again", err)
			}
			if _, err := a.action(Request{Op: "accept", Parent: req.UID}); err == nil {
				t.Fatal("duplicate acceptance")
			}
		})
	}
}

func TestRelay(t *testing.T) {
	if os.Getenv("VC_TEST_NEW_RELAY") != "yes" {
		t.Skip("private deployment smoke test only")
	}
	a, b := testClient(t, "A"), testClient(t, "B")
	dir, _ := os.UserConfigDir()
	raw, e := os.ReadFile(filepath.Join(dir, "VOID Control", "A", "local.dat"))
	if e != nil {
		t.Fatal(e)
	}
	plain, e := unseal(raw)
	if e != nil {
		t.Fatal(e)
	}
	var d Data
	if json.Unmarshal(plain, &d) != nil {
		t.Fatal("invalid initialization")
	}
	a.db.Cred = d.Cred
	a.Ready = true
	must := func(e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
	sync1 := func(a *App) { _, err := a.syncOnce(true); must(err) }
	sync1(a)
	if a.Paired {
		t.Fatal("already paired; refuse to replace")
	}
	ticket, e := a.invite()
	must(e)
	must(b.join(ticket))
	defer func() { var ok any; must(a.db.Cred.call(map[string]string{"op": "revoke"}, &ok)) }()
	c := testClient(t, "B")
	if c.join(ticket) == nil {
		t.Fatal("code reused")
	}
	sync1(b)
	sync1(a)
	if !a.Online || !b.Online {
		t.Fatal("missing heartbeat")
	}
	start := time.Now()
	must(a.emit("chat", "[连通性自检] Windows 发出握手消息。", ""))
	original := a.db.Outbox[0]
	sync1(a)
	sync1(b)
	t.Log("A -> B", time.Since(start))
	if b.Events[len(b.Events)-1].UID != original.UID {
		t.Fatal("delivery")
	}
	a.db.Outbox = []Event{original}
	sync1(a)
	n := len(b.Events)
	sync1(b)
	if len(b.Events) != n {
		t.Fatal("duplicate")
	}
	sync1(a)
	if a.Read < a.last() {
		t.Fatal("receipt")
	}
	must(b.emit("chat", "[连通性自检] 第二个测试客户端已收到，真实 Mac 尚未接入。", ""))
	sync1(b)
	after := a.last()
	sync1(a)
	if a.last() <= after || a.Events[len(a.Events)-1].Sender != "B" {
		t.Fatal("reconnect")
	}
	t.Log("B -> A, replay, receipt, offline sync OK")
}
func TestInvite(t *testing.T) {
	c := testClient(t, "B")
	r, _ := json.Marshal(Invite{"", ""})
	if c.join("VC1."+base64.RawURLEncoding.EncodeToString(r)) == nil {
		t.Fatal("bad code")
	}
	if c.emit("task", "demo", "") == nil {
		t.Fatal("unpaired")
	}
	if _, e := c.action(Request{Op: "send", Kind: "task", Body: "invalid"}); e == nil {
		t.Fatal("unauthorized")
	}
	c.Ready = true
	if e := c.emit("chat", strings.Repeat("中", 25000), ""); e != nil {
		t.Fatal(e)
	}
	raw, _ := os.ReadFile(c.file)
	p, e := unseal(raw)
	if e != nil || !json.Valid(p) {
		t.Fatal("persistence")
	}
}
func TestQueue(t *testing.T) {
	a := testClient(t, "B")
	e := Event{UID: randomID(), Kind: "task"}
	if a.schedule(e) != nil || a.schedule(e) == nil {
		t.Fatal("dedup")
	}
	a.Events = []Event{{Kind: "cancel", Parent: "xx"}}
	if a.schedule(Event{UID: "xx", Kind: "task"}) == nil {
		t.Fatal("cancel")
	}
}
