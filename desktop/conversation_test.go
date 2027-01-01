package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestIslandProtocol(t *testing.T) {
	const id = "test-thread-1225"
	for _, resume := range []bool{false, true} {
		var log bytes.Buffer
		ref := ""
		step3 := `{"id":3,"result":{}}`
		if resume {
			ref = id
			step3 = `{"id":3,"result":{"data":[{"items":[{"type":"userMessage","content":[{"type":"text","text":"原窗口消息"}]},{"type":"agentMessage","text":"原窗口回复"}]}]}}`
		}
		input := strings.Join([]string{
			`{"id":1,"result":{}}`,
			`{"id":2,"result":{"thread":{"id":"test-thread-1225"}}}`, step3,
			`{"id":4,"result":{"turn":{"id":"turn-1"}}}`,
			`{"method":"item/agentMessage/delta","params":{"threadId":"unrelated","delta":"ignored"}}`,
			`{"method":"item/agentMessage/delta","params":{"threadId":"test-thread-1225","delta":"我来看看"}}`,
			`{"method":"item/completed","params":{"threadId":"test-thread-1225","item":{"type":"agentMessage","text":"已经完成"}}}`,
			`{"method":"turn/completed","params":{"threadId":"test-thread-1225","turn":{"status":"completed"}}}`,
		}, "\n")
		srv := appServer{in: json.NewEncoder(&log), out: bufio.NewScanner(strings.NewReader(input))}
		var saved, partial string
		var history []LocalLine
		reply, err := srv.talk(t.TempDir(), ref, "本轮消息", false, func(v string) error { saved = v; return nil }, func(l []LocalLine) { history = l }, func(p string) { partial = p }, privateSession)
		if err != nil || reply != "已经完成" || partial != "我来看看" || saved != id {
			t.Fatal(err, reply, partial)
		}
		wire := log.String()
		if resume {
			if len(history) != 2 || history[0].Text != "原窗口消息" || !strings.Contains(wire, "thread/resume") || strings.Contains(wire, "thread/start") {
				t.Error("incorrect conversation resumed")
			}
		} else if !strings.Contains(wire, "thread/start") || strings.Contains(wire, `"ephemeral":true`) {
			t.Error("not a persistent thread")
		}
		if !strings.Contains(wire, `"threadId":"test-thread-1225"`) || !strings.Contains(wire, `"sandbox":"read-only"`) {
			t.Fatal("incorrect thread or sandbox")
		}
	}
}

func TestFeedbackPrivacy(t *testing.T) {
	a := testClient(t, "B")
	a.Paired = true
	a.Ready = true
	a.handleReply("普通聊天", "私聊回复")
	if len(a.db.Outbox) != 0 {
		t.Fatal("leaked chat")
	}
	a.handleReply("普通聊天", "收到\n"+issueDivider+"\n标题\n网站 https://private.invalid")
	a.handleReply("账号 test@example.com", "收到\n"+issueDivider+"\n标题\n未附信息")
	if len(a.db.Outbox) != 0 {
		t.Fatal("sensitive feedback")
	}
	a.handleReply("产品反馈", "收到\n"+issueDivider+"\n无法切换页面\n点击标签后无变化")
	if len(a.db.Outbox) != 1 || a.db.Outbox[0].Kind != "issue" || strings.Contains(a.db.Outbox[0].Body, "收到") {
		t.Fatal("summary-only delivery")
	}
	ev := a.db.Outbox[0]
	a.db.Outbox = nil
	ev.Seq = 1
	a.acceptSync(Sync{Events: []Event{ev}, Paired: true})
	if len(a.Issues) != 1 || a.Issues[0].Status != "open" || a.NewIssues != 0 || a.Alert.Seq != 0 {
		t.Fatal("local submission incorrectly alerted")
	}
	a.db.NoFeedback = true
	a.handleReply("关掉", "提示\n"+issueDivider+"\n反馈关闭\n不应该发送")
	if len(a.db.Outbox) > 0 {
		t.Fatal("feedback opt out failed")
	}
}

func TestPrivateReplyAfterConsentChange(t *testing.T) {
	for _, scenario := range []string{"new-pair", "feedback-disabled"} {
		t.Run(scenario, func(t *testing.T) {
			a := testClient(t, "B")
			a.Ready, a.Paired, a.Chat.Working = true, true, true
			if scenario == "new-pair" {
				a.acceptSync(Sync{Paired: false})
				a.acceptSync(Sync{Paired: true})
			} else {
				for _, mode := range []string{"off", "on"} {
					if _, err := a.action(Request{Op: "autoFeedback", Mode: mode}); err != nil {
						t.Fatal(err)
					}
				}
			}
			a.Chat.Working = false
			a.handleReply("产品反馈", "已记录\n"+issueDivider+"\n无法操作\n按钮点击没有反应")
			if len(a.db.Outbox) != 0 || len(a.Chat.Lines) != 2 || a.Chat.Lines[0].Text != "已记录" {
				t.Fatal("an in-flight private summary outlived its original sharing consent")
			}
		})
	}
}

func TestNotices(t *testing.T) {
	for _, me := range []string{"A", "B"} {
		a := testClient(t, me)
		peer := map[string]string{"A": "B", "B": "A"}[me]
		next := func(list ...Event) { a.acceptSync(Sync{Events: list, Paired: true}) }
		next(Event{Seq: 1, Kind: "chat", Sender: peer})
		if a.Alert.Seq != 0 {
			t.Fatal("startup alert")
		}
		next(Event{Seq: 2, Kind: "chat", Sender: me})
		if a.Alert.Seq != 0 {
			t.Fatal("notified self")
		}
		e := Event{UID: "issue", Kind: "issue", Seq: 3, Sender: peer, Body: "Title\nDetails"}
		next(e)
		next(e)
		if a.Alert.Seq != 3 || a.NewIssues != 1 || a.NewChat != 1 {
			t.Fatal("issue alert duplication")
		}
		next(Event{Seq: 4, Kind: "chat", Sender: peer})
		if a.Alert.Seq != 4 || a.NewChat != 2 {
			t.Fatal("chat alert")
		}
		a.readInbox("chat", 4)
		if a.NewChat != 0 || a.NewIssues != 1 || a.Alert.Seq != 0 {
			t.Fatal("read isolation")
		}
		next(Event{Seq: 5, Kind: "issue_state", Parent: "issue", Body: "done", Sender: peer})
		if a.Issues[0].Status != "done" || a.NewIssues != 2 {
			t.Fatal("status notification")
		}
		a.readInbox("issues", 5)
		if a.NewIssues != 0 {
			t.Fatal("read")
		}
	}
}
