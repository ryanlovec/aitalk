package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestAdapterProtocol(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "fixture.go")
	src := `package main
import("io";"os";"strings";"fmt";"path/filepath")
func main(){
 text,_:=io.ReadAll(os.Stdin)
 if strings.Contains(string(text),"直播目录自检"){
  dir,_:=os.Getwd()
  if filepath.Base(dir)!="live"||!strings.Contains(string(text),"ryanlovec/boss-Dashboard")||!strings.Contains(string(text),"复盘重点")||!strings.Contains(string(text),"先前直播消息")||strings.Contains(string(text),"灵动岛资料")||strings.Contains(string(text),"private-chat")||strings.Contains(string(text),"ryanlovec/aitalk"){os.Exit(8)}
 }
 mode:="read-only"
 if strings.Contains(string(text),"写入自检"){mode="workspace-write"}
 if !strings.Contains(string(text),"本地接口自检") || !strings.Contains(strings.Join(os.Args," "),"--sandbox "+mode) {os.Exit(1)}
 if strings.Contains(strings.Join(os.Args," "),"--ephemeral") {os.Exit(2)}
 fmt.Println("{\"type\":\"thread.started\",\"thread_id\":\"fixture-thread-199\"}")
 fmt.Println("{\"type\":\"item.completed\",\"item\":{\"type\":\"agent_message\",\"text\":\"格式正确\"}}")
}`
	if e := os.WriteFile(file, []byte(src), 0600); e != nil {
		t.Fatal(e)
	}
	bin := filepath.Join(dir, "fixture")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if raw, err := exec.Command("go", "build", "-trimpath", "-o", bin, file).CombinedOutput(); err != nil {
		t.Fatal(string(raw))
	}
	a := testClient(t, "B")
	a.cli.path = bin
	a.Paired = true
	a.Folder = dir
	ctx, stop := context.WithTimeout(context.Background(), time.Second*10)
	defer stop()
	out, err := a.runCodex(ctx, dir, "read", Event{Kind: "task", UID: "event-1", Body: "本地接口自检"}, "")
	if a.db.TaskThreads["event-1"].Thread != "fixture-thread-199" {
		t.Fatal("missing task thread", err)
	}
	if err != nil || out != "格式正确" {
		t.Fatal(err, out)
	}
	t.Run("other-workspace", func(t *testing.T) {
		remote := testClient(t, "B")
		remote.cli.path = bin
		remote.Ready, remote.CLI = true, "ChatGPT 已登录"
		remote.acceptSync(Sync{Paired: true, Online: true, PeerVersion: "0.9.0"})
		if err := remote.arm("write", remote.Folder); err != nil {
			t.Fatal(err)
		}
		remote.Chat.Lines = []LocalLine{{User: true, Text: "private-chat"}}
		request := Event{UID: "vc_live_task", Kind: "task", Seq: 4, Sender: "A", Body: "本地接口自检 写入自检 直播目录自检"}
		remote.acceptSync(Sync{Paired: true, Online: true, PeerVersion: "0.9.0", Events: []Event{
			{UID: "vc_void_recent", Seq: 1, Kind: "chat", Sender: "A", Body: "灵动岛资料"},
			{UID: "vc_live_recent", Seq: 2, Kind: "chat", Sender: "A", Body: "先前直播消息"},
			{UID: "vc_live_focus_test", Seq: 3, Kind: "chat", Sender: "A", Body: "复盘重点"},
			request,
		}})
		close(remote.queue)
		remote.worker()
		if remote.currentSpace() != defaultSpace || len(remote.db.Outbox) != 2 || remote.db.Outbox[1].Kind != "result" || eventSpace(remote.db.Outbox[1]) != liveSpace {
			t.Fatal("wrong project, directory, recent history or result")
		}
		if remote.db.TaskThreads[request.UID].Folder != remote.spaceDir(liveSpace) || len(remote.snapshot().Pending) != 0 {
			t.Fatal("cross-project reply or task conversation")
		}
	})
	for _, role := range []string{"A", "B"} {
		t.Run("direct-to-"+role, func(t *testing.T) {
			remote := testClient(t, role)
			remote.cli.path = bin
			remote.CLI = "ChatGPT 已登录"
			remote.Ready = true
			remote.acceptSync(Sync{Paired: true, Online: true})
			mode, body := "read", "本地接口自检"
			if role == "B" {
				mode, body = "write", "本地接口自检 写入自检"
			}
			if err := remote.arm(mode, remote.Folder); err != nil {
				t.Fatal(err)
			}
			sender := testClient(t, map[string]string{"A": "B", "B": "A"}[role])
			sender.Paired, sender.Ready = true, true
			if _, err := sender.action(Request{Op: "send", Kind: "task", Body: body}); err != nil {
				t.Fatal(err)
			}
			request := sender.db.Outbox[0]
			request.Seq = 1
			batch := Sync{Paired: true, Online: true, Events: []Event{request}}
			remote.acceptSync(batch)
			remote.acceptSync(batch)
			close(remote.queue)
			remote.worker()
			replies := remote.db.Outbox
			if len(replies) != 2 || replies[0].Kind != "start" || replies[1].Kind != "result" || replies[1].Parent != request.UID || replies[1].Body != "格式正确" {
				t.Fatal("unexpected command count, sandbox or reply")
			}
			sender.Mode = "write"
			sender.Events = []Event{request}
			replies[0].Seq, replies[1].Seq = 2, 3
			sender.acceptSync(Sync{Paired: true, Online: true, Events: replies})
			if len(sender.queue) != 0 {
				t.Fatal("direct answer incorrectly started another AI")
			}
		})
	}
}
