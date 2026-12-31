package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestProjectQueueWriterAndRecovery(t *testing.T) {
	const ref = "project-thread-123"
	const body = "VOID 项目动态 · 仅检查这些群聊消息是否有问题反馈 #4\n\n[#4] 选项挡住输入框"
	const id = "void-project-2-4"
	item := func(who, text string) any {
		if who == "userMessage" {
			return map[string]any{"type": who, "content": []any{map[string]any{"type": "text", "text": text}}}
		}
		return map[string]any{"type": who, "text": text}
	}
	turn := func(prompt, status, response string) any {
		items := []any{item("userMessage", prompt)}
		if response != "" {
			items = append(items, item("agentMessage", response))
		}
		return map[string]any{"items": items, "status": status}
	}
	entry := map[string]any{"clientUserMessageId": id, "input": []any{map[string]any{"type": "text", "text": body}}}
	done := map[string]any{"data": []any{turn("其他用户发言", "completed", "不要引用我的私聊"), turn(body, "completed", "反馈 #4｜挡住输入框")}}
	empty := map[string]any{"data": []any{}}
	for _, scenario := range []string{"recover", "queued", "add", "inflight", "race", "no-support"} {
		t.Run(scenario, func(t *testing.T) {
			var input, output bytes.Buffer
			i := 0
			reply := func(data any) {
				i++
				f := map[string]any{"id": i, "result": data}
				if code, ok := data.(string); ok {
					f = map[string]any{"id": i, "error": map[string]any{"message": code, "code": -32600}}
				}
				_ = json.NewEncoder(&input).Encode(f)
			}
			reply(map[string]any{})
			switch scenario {
			case "recover":
				reply(done)
			case "inflight":
				reply(map[string]any{"data": []any{turn(body, "interrupted", "")}})
				reply(done)
			default:
				reply(empty)
				reply("thread already has an active writer")
				switch scenario {
				case "queued":
					reply(map[string]any{"data": []any{entry}})
					reply(done)
				case "race":
					reply(empty)
					reply(done)
				case "add":
					reply(empty)
					reply(empty)
					reply(map[string]any{"queuedSubmission": entry})
					reply(done)
				case "no-support":
					reply("unknown method")
				}
			}
			acc := 0
			srv := appServer{in: json.NewEncoder(&output), out: bufio.NewScanner(&input)}
			answer, err := srv.talk(t.TempDir(), ref, body, false, func(string) error { t.Fatal("changed thread"); return nil }, nil, nil, sessionPurpose{batchID: id, accepted: func() error { acc++; return nil }})
			sent := output.String()
			if strings.Contains(sent, "thread/start") || strings.Contains(sent, "turn/start") || strings.Contains(sent, "thread/queue/delete") || strings.Count(sent, "thread/queue/add") != map[string]int{"add": 1}[scenario] {
				t.Fatal("unexpected submission", scenario)
			}
			if scenario == "no-support" {
				if err == nil || acc != 0 {
					t.Fatal("must retain batch")
				}
				return
			}
			if err != nil || acc != 1 || answer != "反馈 #4｜挡住输入框" {
				t.Fatal(scenario, err, acc, answer)
			}
		})
	}
}

func TestCitedFeedback(t *testing.T) {
	event := Event{Kind: "chat", Seq: 4, Sender: "B", UID: strings.Repeat("r", 36), Body: "候选框挡住输入框了"}
	for _, row := range []struct {
		reply string
		want  int
	}{
		{"进度更新，用户反馈候选框挡住输入框（#4），请查看。", 1},
		{"反馈 #4｜候选框挡住输入框\n用户反馈候选框挡住输入框（#4）", 1},
		{"用户没有反馈候选框挡住输入框（#4）", 0},
		{"无需反馈候选框挡住输入框（#4）", 0},
		{"用户反馈候选框挡住输入框（#5）", 0},
		{"用户反馈另一个问题（#4）", 0},
		{"用户反馈候选框挡住输入框", 0},
		{"引用事件（#4）", 0},
	} {
		a := testClient(t, "A")
		a.Ready = true
		a.Paired = true
		a.projectFeedback(row.reply, []Event{event})
		if len(a.db.Outbox) != row.want {
			t.Fatal("incorrect match", row.reply)
		}
		if row.want == 1 && !strings.HasSuffix(a.db.Outbox[0].Body, "\n"+event.Body) {
			t.Fatal("published assistant text")
		}
	}
}

func TestPendingProjectBoundary(t *testing.T) {
	var wire bytes.Buffer
	packet := `{"id":1,"result":{"data":[{"status":"interrupted","completedAt":1,"items":[{"type":"userMessage","content":[{"type":"text","text":"batch"}]}]}]}}`
	s := appServer{in: json.NewEncoder(&wire), out: bufio.NewScanner(strings.NewReader(packet))}
	if _, found, err := s.projectReply("thread", "batch"); !found || err != errNoProjectReply {
		t.Fatal("stopped turn would block future batches")
	}
	a := testClient(t, "A")
	a.db.Projects = map[string]projectRef{a.Folder: {Thread: "existing-project", Through: 5, Pending: 6}}
	a.Events = []Event{{Seq: 6, Kind: "chat", Sender: "B", Body: "排队中"}, {Seq: 8, Kind: "chat", Sender: "A", Body: "稍后同步"}}
	if p := a.projectHistory(8); p.Through != 6 || p.Count != 1 || strings.Contains(p.Text, "稍后同步") {
		t.Fatal("retry changed payload")
	}
	if !sameProjectBatch("VOID 项目动态 · 旧说明\n\n内容", "VOID 项目动态 · 新说明\n\n内容") || sameProjectBatch("VOID 项目动态 · 说明\n\n内容", "VOID 项目动态 · 说明\n\n不同内容") {
		t.Fatal("incorrect recovery")
	}
}
