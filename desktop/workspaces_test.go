package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWorkspaceBindings(t *testing.T) {
	a := testClient(t, "A")
	old := a.Folder
	a.db.Workspace, a.db.Spaces = "", nil
	a.db.Thread = "private-first-chat"
	a.db.Projects = map[string]projectRef{old: {Thread: "previous-project", Through: 7}}
	a.db.AutoProjects = map[string]int{old: 3}
	if err := a.save(); err != nil {
		t.Fatal(err)
	}
	a = &App{file: a.file}
	if err := a.load(); err != nil {
		t.Fatal(err)
	}
	if a.currentSpace() != defaultSpace || !a.snapshot().Project.Auto || len(a.snapshot().Workspaces) != 2 {
		t.Fatal("existing workspace migration")
	}
	makeDir := func(files ...string) string {
		dir := t.TempDir()
		for _, name := range files {
			path := filepath.Join(dir, name)
			if os.MkdirAll(filepath.Dir(path), 0700) != nil || os.WriteFile(path, nil, 0600) != nil {
				t.Fatal("fixture checkout")
			}
		}
		return dir
	}
	live := makeDir("boss_dashboard/__init__.py", "pyproject.toml")
	island := makeDir("desktop/go.mod", "frontend/app.jsx")
	if a.bindSource(liveSpace, island) == nil || a.bindSource(defaultSpace, live) == nil || a.bindSource("third", island) == nil {
		t.Fatal("mismatched project accepted")
	}
	if err := a.bindSource(defaultSpace, island); err != nil {
		t.Fatal(err)
	}
	if err := a.bindSource(liveSpace, live); err != nil {
		t.Fatal(err)
	}
	if a.db.Projects[island].Thread != "previous-project" || a.db.Projects[island].Through != 7 || !a.snapshot().Project.Auto {
		t.Fatal("lost original project conversation")
	}
	a.Chat.Lines = []LocalLine{{User: true, Text: "island-only"}}
	if err := a.selectSpace(liveSpace); err != nil {
		t.Fatal(err)
	}
	if a.Chat.Thread != "" || len(a.Chat.Lines) != 0 || a.snapshot().Project.Thread || a.Folder != live {
		t.Fatal("other project's private chat or thread is visible")
	}
	if err := a.arm("off", island); err == nil {
		t.Fatal("same folder assigned to both projects")
	}
	a.db.Thread = "private-second-chat"
	a.Chat.Thread = a.db.Thread
	if err := a.selectSpace(defaultSpace); err != nil || a.Chat.Thread != "private-first-chat" || len(a.Chat.Lines) != 1 {
		t.Fatal("lost private chat on return", err)
	}
	b := &App{file: a.file}
	if err := b.load(); err != nil || b.Folder != island || b.spaceDir(liveSpace) != live {
		t.Fatal("workspace binding not persistent", err)
	}
	if err := b.selectSpace(liveSpace); err != nil || b.Chat.Thread != "private-second-chat" {
		t.Fatal("lost second chat", err)
	}
}

func TestWorkspaceDelivery(t *testing.T) {
	for _, role := range []string{"A", "B"} {
		t.Run(role, func(t *testing.T) {
			local := testClient(t, role)
			peer := testClient(t, map[string]string{"A": "B", "B": "A"}[role])
			for _, c := range []*App{local, peer} {
				c.Ready = true
				c.acceptSync(Sync{Paired: true, Online: true, PeerVersion: "0.9.0"})
			}
			seq := 0
			deliver := func(c *App, x Request) Event {
				t.Helper()
				if _, err := c.action(x); err != nil {
					t.Fatal(err)
				}
				if len(c.db.Outbox) != 1 {
					t.Fatalf("unexpected outbound count %d", len(c.db.Outbox))
				}
				m := c.db.Outbox[0]
				c.db.Outbox = nil
				seq++
				m.Seq = seq
				for _, dest := range []*App{local, peer} {
					s := Sync{Paired: true, Online: true, PeerVersion: "0.9.0", Events: []Event{m}}
					dest.acceptSync(s)
					dest.acceptSync(s)
				}
				return m
			}
			deliver(local, Request{Op: "send", Kind: "chat", Body: "island-only"})
			if err := local.selectSpace(liveSpace); err != nil {
				t.Fatal(err)
			}
			if _, err := local.action(Request{Op: "send", Workspace: defaultSpace, Kind: "chat", Body: "stale"}); err == nil {
				t.Fatal("stale editor leaked a message")
			}
			if _, err := local.action(Request{Op: "shareFocus", Body: "https://private.invalid"}); err == nil {
				t.Fatal("private reference accepted")
			}
			deliver(local, Request{Op: "shareFocus", Workspace: liveSpace, Body: "处理本场录像的字幕"})
			task := deliver(local, Request{Op: "send", Workspace: liveSpace, Kind: "task", Body: "live-only"})
			if peer.currentSpace() != defaultSpace || len(peer.snapshot().Events) != 1 || peer.snapshot().NewChat != 1 || peer.Alert.Workspace != liveSpace {
				t.Fatal("incoming task switched the active project or mixed histories")
			}
			if err := peer.readInbox("chat", seq); err != nil || peer.NewChat != 2 || peer.Alert.Seq != seq {
				t.Fatal("reading the island cleared the other project")
			}
			history := peer.historyFor(liveSpace, seq)
			if history.Count != 2 || !strings.Contains(history.Context, "ryanlovec/boss-Dashboard") || !strings.Contains(history.Context, "本场录像") || strings.Contains(history.Text, "island-only") {
				t.Fatal("invalid project context")
			}
			if strings.Contains(peer.projectHistory(seq).Text, "live-only") || strings.Contains(peer.spaceContext(defaultSpace), "本场录像") {
				t.Fatal("live context in island conversation")
			}
			if err := peer.selectSpace(liveSpace); err != nil || peer.snapshot().NewChat != 2 {
				t.Fatal("lost unread badge")
			}
			issue := deliver(peer, Request{Op: "addIssue", Body: "字幕错位\n时间轴对不上"})
			if err := peer.selectSpace(defaultSpace); err != nil {
				t.Fatal(err)
			}
			if _, err := peer.action(Request{Op: "issueState", Parent: issue.UID, Mode: "done"}); err == nil {
				t.Fatal("changed another project's issue")
			}
			deliver(peer, Request{Op: "addIssue", Body: "字幕错位\n时间轴对不上"})
			if len(local.snapshot().Issues) != 1 || len(peer.snapshot().Issues) != 1 || peer.snapshot().Issues[0].ID == issue.UID {
				t.Fatal("issue scoping")
			}
			if err := peer.emit("result", "live-result", task.UID); err != nil || spaceOf(peer.db.Outbox[0].UID) != liveSpace {
				t.Fatal("result did not follow parent")
			}
			if err := local.selectSpace(defaultSpace); err != nil {
				t.Fatal(err)
			}
			local.projectFeedback("反馈 #3｜live-only", []Event{task})
			if len(local.db.Outbox) != 1 || spaceOf(local.db.Outbox[0].UID) != liveSpace {
				t.Fatal("background feedback not scoped to source")
			}
		})
	}
}

func TestLegacyWorkspacePeer(t *testing.T) {
	a := testClient(t, "A")
	a.Ready = true
	a.acceptSync(Sync{Paired: true, PeerVersion: "0.8.0", Events: []Event{{UID: "older-chat", Kind: "chat", Seq: 1, Sender: "B"}}})
	if len(a.snapshot().Events) != 1 || !a.snapshot().LegacyPeer {
		t.Fatal("legacy client not recognized")
	}
	if err := a.selectSpace(liveSpace); err != nil {
		t.Fatal(err)
	}
	if _, err := a.action(Request{Op: "send", Kind: "task", Body: "do not run"}); err == nil || len(a.db.Outbox) != 0 {
		t.Fatal("legacy peer would run in the wrong directory")
	}
	if _, err := a.action(Request{Op: "send", Kind: "chat", Body: "just chat"}); err != nil || len(a.snapshot().Events) != 0 {
		t.Fatal("legacy text compatibility", err)
	}
}
