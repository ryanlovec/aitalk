package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestLocalProjectHistory(t *testing.T) {
	a := testClient(t, "A")
	a.Chat.Lines = []LocalLine{{User: true, Text: "private-only"}}
	a.db.Outbox = []Event{{Kind: "chat", Body: "not-delivered"}}
	a.db.Thread = "private-local-1234"
	a.acceptSync(Sync{Paired: true, Online: true, Events: []Event{
		{Seq: 1, UID: "first", Kind: "chat", Sender: "B", Body: "project chat"},
		{Seq: 2, UID: "issue", Kind: "issue", Sender: "B", Body: "issue-only\nmessage"},
		{Seq: 3, UID: "task", Kind: "task", Sender: "B", Body: "shared task"},
		{Seq: 4, UID: "reply", Kind: "result", Sender: "A", Body: "shared result"},
	}})
	p := a.projectHistory(4)
	if p.Count != 3 || !strings.Contains(p.Text, "project chat") || !strings.Contains(p.Text, "shared result") || strings.Contains(p.Text, "private-only") || strings.Contains(p.Text, "not-delivered") || strings.Contains(p.Text, "issue-only") {
		t.Fatal("incorrect project projection")
	}
	if len(a.queue) != 0 || a.Project.Working {
		t.Fatal("viewing history started a model")
	}
	a.db.Projects = map[string]projectRef{a.Folder: {Thread: "project-ref-9999", Through: 3}}
	p = a.projectHistory(4)
	if p.Count != 1 || !p.Thread || strings.Contains(p.Text, "project chat") {
		t.Fatal("handoff duplicated history")
	}
	dir := a.Folder
	a.rememberTask("task", dir, "task-ref-99999")
	if !a.snapshot().Events[2].LocalThread {
		t.Fatal("local task missing")
	}
	b := &App{file: a.file}
	if err := b.load(); err != nil || b.db.Projects[b.Folder].Through != 3 || b.db.TaskThreads["task"].Thread != "task-ref-99999" {
		t.Fatal("lost project on restart", err)
	}
	if err := a.arm("off", t.TempDir()); err != nil || a.Folder == dir || a.Mode != "off" {
		t.Fatal("cannot save directory in chat mode", err)
	}
	if a.snapshot().Project.Thread || a.snapshot().Events[2].LocalThread {
		t.Fatal("cross-project thread leak")
	}
	old := cliPath
	cliPath = "test-unreachable"
	defer func() { cliPath = old }()
	a.CLI = "ChatGPT 已登录"
	if _, err := a.action(Request{Op: "projectContinue", Through: 4, Folder: dir, Body: p.Text}); err == nil {
		t.Fatal("stale preview accepted")
	}
	if _, err := a.action(Request{Op: "projectContinue", Through: 4, Folder: a.Folder, Body: "unseen"}); err == nil {
		t.Fatal("unconfirmed import")
	}
	if err := a.arm("off", dir); err != nil || !a.snapshot().Project.Thread {
		t.Fatal("cannot resume existing project")
	}
	a.resetProjects()
	if a.snapshot().Project.Thread || len(a.db.TaskThreads) != 0 || a.db.Thread != "private-local-1234" {
		t.Fatal("pairing separation failed")
	}
}
func TestProjectContinuationProtocol(t *testing.T) {
	const id = "test-project-thread"
	for _, resume := range []bool{false, true} {
		var wire bytes.Buffer
		lines := []string{`{"id":1,"result":{}}`, `{"id":2,"result":{"thread":{"id":"test-project-thread"}}}`, `{"id":3,"result":{}}`}
		ref := ""
		if resume {
			ref = id
		} else {
			lines = append(lines, `{"id":4,"result":{}}`)
		}
		lines = append(lines, `{"method":"item/completed","params":{"threadId":"test-project-thread","item":{"type":"agentMessage","text":"ok"}}}`, `{"method":"turn/completed","params":{"threadId":"test-project-thread","turn":{"status":"completed"}}}`)
		srv := appServer{in: json.NewEncoder(&wire), out: bufio.NewScanner(strings.NewReader(strings.Join(lines, "\n")))}
		answer, err := srv.talk(t.TempDir(), ref, "project only", false, func(s string) error {
			if s != id {
				t.Fatal("different target")
			}
			return nil
		}, nil, func(string) {}, sessionPurpose{name: "Project", instructions: projectInstructions})
		sent := wire.String()
		if err != nil || answer != "ok" || strings.Contains(sent, issueDivider) || strings.Contains(sent, "thread/turns/list") || strings.Contains(sent, "thread/resume") != resume || !strings.Contains(sent, `"sandbox":"read-only"`) {
			t.Fatal("unsafe project protocol", err)
		}
	}
}
