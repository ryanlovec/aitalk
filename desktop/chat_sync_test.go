package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPermissionDefaultsAndResume(t *testing.T) {
	for _, mode := range []string{"", "read", "off", "write"} {
		a := testClient(t, "A")
		a.CLI = "ChatGPT 已登录"
		a.db.PreferredMode = mode
		old := Event{Seq: 4, UID: "historical", Sender: "B", Kind: "task"}
		a.acceptSync(Sync{Paired: true, Online: true, Events: []Event{old}})
		a.restoreMode()
		want := mode
		if want == "" {
			want = "write"
		}
		if len(a.queue) != 0 || a.Mode != want {
			t.Fatal("mode or replay", mode, a.Mode)
		}
		a.acceptSync(Sync{Paired: true, Online: true, Events: []Event{{Seq: 5, UID: "new-task", Sender: "B", Kind: "task"}}})
		if (len(a.queue) == 1) != (want != "off") {
			t.Fatal("unexpected new task handling", mode)
		}
		if _, err := a.action(Request{Op: "arm", Mode: "off"}); err != nil {
			t.Fatal(err)
		}
		b := &App{file: a.file}
		if err := b.load(); err != nil || b.db.PreferredMode != "off" {
			t.Fatal("paused setting lost")
		}
	}
}
func TestInputLayers(t *testing.T) {
	for _, v := range []int32{collapsed, notifying} {
		if islandLayer(v, true) != 26 {
			t.Fatal("lost menu position")
		}
	}
	for _, v := range []int32{chatting, workspace} {
		if islandLayer(v, false) != 3 || islandLayer(v, true) != 0 {
			t.Fatal("candidate panel would be covered")
		}
	}
}
func TestSharedFeedbackSafety(t *testing.T) {
	e := Event{Kind: "chat", Seq: 12, UID: strings.Repeat("x", 40), Sender: "B", Body: "我遇到一个问题，中文候选词被挡住了，请修复"}
	for _, role := range []string{"A", "B"} {
		a := testClient(t, role)
		a.Paired = true
		a.Ready = true
		a.projectFeedback("反馈 #18｜不能引用下一批", []Event{e})
		a.projectFeedback("普通确认", []Event{e})
		a.projectFeedback("反馈 #12｜违规私聊", []Event{{Seq: 12, Kind: "result", UID: e.UID, Body: "不分享"}})
		if len(a.db.Outbox) != 0 {
			t.Fatal("out-of-batch or task injected")
		}
		a.projectFeedback("收到\n反馈 #12｜中文候选词被挡住了\n反馈 #12｜重复", []Event{e})
		if len(a.db.Outbox) != 1 {
			t.Fatal("missing card or duplicate")
		}
		m := a.db.Outbox[0]
		if m.Kind != "issue" || m.UID != "feedback_"+e.UID || m.Body != "中文候选词被挡住了\n"+e.Body {
			t.Fatal("incorrect attachment")
		}
		m.Seq = 13
		a.db.Outbox = nil
		a.acceptSync(Sync{Paired: true, Events: []Event{e, m, m}})
		a.projectFeedback("反馈 #12｜重复", []Event{e})
		if len(a.Issues) != 1 || len(a.db.Outbox) != 0 {
			t.Fatal("duplicate after reconnect")
		}
		if _, err := a.action(Request{Op: "issueState", Parent: m.UID, Mode: "doing"}); err != nil || a.snapshot().Issues[0].Status != "doing" {
			t.Fatal("inline status", err)
		}
	}
}
func TestFeedbackNoPrivateText(t *testing.T) {
	a := testClient(t, "A")
	a.Paired = true
	a.Ready = true
	e := Event{Kind: "chat", Seq: 2, UID: strings.Repeat("a", 45), Body: "反馈这个问题"}
	a.projectFeedback("反馈 #2｜别的私人对话里有人名", []Event{e})
	if len(a.db.Outbox) != 1 || strings.Contains(a.db.Outbox[0].Body, "私人对话") {
		t.Fatal("private text in shared result")
	}
	a.db.Outbox = nil
	e.Body = "我有个问题，请保密"
	a.projectFeedback("反馈 #2｜有个问题", []Event{e})
	if len(a.db.Outbox) != 0 {
		t.Fatal("ignored privacy")
	}
	a.db.NoFeedback = true
	e.Body = "候选词挡住了"
	a.projectFeedback("反馈 #2｜候选词", []Event{e})
	if len(a.db.Outbox) != 0 {
		t.Fatal("feedback disabled")
	}
}
func TestSyncExistingProjectOnly(t *testing.T) {
	dir := t.TempDir()
	src := `package main
import("os";"bufio";"encoding/json";"strings")
func main(){
 scan:=bufio.NewScanner(os.Stdin)
 enc:=json.NewEncoder(os.Stdout)
 for scan.Scan(){
  var req struct{Method string;ID int;Params struct{ThreadID string;Input []struct{Text string}}}
  json.Unmarshal(scan.Bytes(),&req)
  switch req.Method{
   case "initialize":enc.Encode(map[string]any{"id":req.ID,"result":map[string]any{}})
   case "initialized":
   case "thread/turns/list":
    enc.Encode(map[string]any{"id":req.ID,"result":map[string]any{"data":[]any{}}})
   case "thread/resume":
    if req.Params.ThreadID!="project-only-123"{os.Exit(4)}
    enc.Encode(map[string]any{"id":req.ID,"result":map[string]any{"thread":map[string]any{"id":req.Params.ThreadID}}})
   case "turn/start":
    v:=req.Params.Input[0].Text
    if !strings.Contains(v,"ryanlovec/aitalk")||strings.Contains(v,"另一个直播项目")||!strings.Contains(v,"候选词挡住了")||!strings.Contains(v,"#4")||strings.Contains(v,"private-line")||strings.Contains(v,"previous"){os.Exit(3)}
    enc.Encode(map[string]any{"id":req.ID,"result":map[string]any{"turn":map[string]any{"id":"test-turn"}}})
    enc.Encode(map[string]any{"method":"item/completed","params":map[string]any{"item":map[string]any{"type":"agentMessage","text":"反馈 #4｜候选词挡住了"}}})
    enc.Encode(map[string]any{"method":"turn/completed","params":map[string]any{"turn":map[string]any{"status":"completed"}}})
   default:os.Exit(9)
  }
 }
}`
	exe := filepath.Join(dir, "protocol")
	if runtime.GOOS == "windows" {
		exe += ".exe"
	}
	path := filepath.Join(dir, "protocol.go")
	if err := os.WriteFile(path, []byte(src), 0600); err != nil {
		t.Fatal(err)
	}
	if raw, err := exec.Command("go", "build", "-trimpath", "-o", exe, path).CombinedOutput(); err != nil {
		t.Fatal(err, string(raw))
	}
	old := cliPath
	cliPath = exe
	defer func() { cliPath = old }()
	a := testClient(t, "A")
	a.Paired = true
	a.Ready = true
	a.CLI = "ChatGPT 已登录"
	a.Chat.Lines = []LocalLine{{User: true, Text: "private-line"}}
	a.acceptSync(Sync{Paired: true, Events: []Event{{Kind: "chat", Body: "previous", Sender: "A", Seq: 3}}})
	a.db.Projects = map[string]projectRef{a.Folder: {Thread: "project-only-123", Through: 3}}
	if _, err := a.action(Request{Op: "autoProject", Folder: a.Folder, Mode: "on"}); err != nil {
		t.Fatal(err)
	}
	ev := Event{Kind: "chat", Body: "输入法候选词挡住了", Seq: 4, UID: strings.Repeat("y", 36), Sender: "B"}
	a.acceptSync(Sync{Paired: true, Events: []Event{ev, {Kind: "chat", Body: "另一个直播项目", Seq: 5, UID: "vc_live_elsewhere", Sender: "B"}}})
	if err := a.selectSpace(liveSpace); err != nil {
		t.Fatal(err)
	}
	a.Lock()
	now := time.Now()
	a.syncProject(now)
	if a.Project.Working {
		t.Fatal("missing debounce")
	}
	a.syncProject(now.Add(8 * time.Second))
	a.Unlock()
	for i := 0; i < 200 && a.snapshot().Project.Working; i++ {
		time.Sleep(35 * time.Millisecond)
	}
	if a.currentSpace() != liveSpace || len(a.snapshot().Pending) != 0 || len(a.snapshot().Issues) != 0 {
		t.Fatal("inactive workspace sync leaked into active project")
	}
	if err := a.selectSpace(defaultSpace); err != nil {
		t.Fatal(err)
	}
	current := a.snapshot()
	if current.Project.Through != 4 || current.Project.Working || current.Project.Waiting || len(current.Pending) != 1 || len(current.Issues) != 1 || current.Project.Error != "" {
		t.Fatalf("project: %+v, issues %v", current.Project, len(current.Issues))
	}
	a.Lock()
	a.syncProject(now.Add(25 * time.Second))
	a.Unlock()
	if a.snapshot().Project.Working {
		t.Fatal("duplicate sync")
	}
	b := &App{file: a.file}
	if err := b.load(); err != nil || !b.snapshot().Project.Auto || b.snapshot().Project.Through != 4 {
		t.Fatal("sync lost after restart", err)
	}
}
