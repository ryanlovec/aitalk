package main

import (
	"errors"
	"strings"
	"time"
)

var errNoProjectReply = errors.New("项目记录已进入 Codex，未收到完整回复，请在原会话中查看")

// The desktop may keep a project thread loaded between turns. Submit to
// its official queue without taking ownership of the writer or changing
// another client's pending messages. Private chats never use this path.
func (s *appServer) queueProject(ref, text string, purpose sessionPurpose) (string, error) {
	type submission struct {
		ClientUserMessageID string
		Input               []struct{ Type, Text string }
	}
	var queue struct{ Data []submission }
	if err := s.call("thread/queue/list", map[string]any{"threadId": ref, "limit": 100}, &queue); err != nil {
		return "", err
	}
	for _, item := range queue.Data {
		if item.ClientUserMessageID == purpose.batchID {
			if len(item.Input) != 1 || !sameProjectBatch(item.Input[0].Text, text) {
				return "", errors.New("Codex 正在等待处理另一批记录，暂缓同步")
			}
			return s.waitProject(ref, text, "", purpose.accepted)
		}
	}
	// Check again after the writer conflict: the previous queue entry may
	// already have become a live turn.
	answer, found, err := s.projectReply(ref, text)
	if err != nil {
		return "", err
	}
	if found {
		return s.waitProject(ref, text, answer, purpose.accepted)
	}
	var reply struct{ QueuedSubmission submission }
	params := map[string]any{
		"threadId": ref, "clientUserMessageId": purpose.batchID,
		"input": []map[string]any{{"type": "text", "text": text, "text_elements": []any{}}},
	}
	if err := s.call("thread/queue/add", params, &reply); err != nil {
		return "", err
	}
	if reply.QueuedSubmission.ClientUserMessageID != purpose.batchID {
		return "", errors.New("Codex 尚未确认这批记录，稍后自动核对")
	}
	return s.waitProject(ref, text, "", purpose.accepted)
}

func sameProjectBatch(a, b string) bool {
	if a == b {
		return true
	}
	// Reconnecting after changing feedback settings may change only the
	// instructions above the same immutable event batch.
	if !strings.HasPrefix(a, "VOID 项目动态 · ") || !strings.HasPrefix(b, "VOID 项目动态 · ") {
		return false
	}
	_, left, ok := strings.Cut(a, "\n\n")
	_, right, valid := strings.Cut(b, "\n\n")
	return ok && valid && left != "" && left == right
}

// Match the complete user input, never the latest assistant message. The
// owner can keep chatting while VOID waits for its own precise turn.
func (s *appServer) projectReply(ref, text string) (string, bool, error) {
	var page struct {
		Data []struct {
			Status                 string
			StartedAt, CompletedAt int64
			Items                  []threadItem
		}
	}
	err := s.call("thread/turns/list", map[string]any{"threadId": ref, "limit": 12, "sortDirection": "desc", "itemsView": "full"}, &page)
	if err != nil {
		return "", false, err
	}
	for _, turn := range page.Data {
		ours, answer := false, ""
		for _, item := range turn.Items {
			switch item.Type {
			case "userMessage":
				if len(item.Content) == 1 && item.Content[0].Type == "text" && sameProjectBatch(item.Content[0].Text, text) {
					ours = true
				}
			case "agentMessage":
				if item.Phase != "commentary" && item.Text != "" {
					answer = item.Text
				}
			}
		}
		if ours {
			// A second app-server can temporarily report an active turn as
			// interrupted before the owner flushes the final response.
			if turn.Status == "completed" && answer != "" {
				return answer, true, nil
			}
			stopped := turn.Status == "interrupted" && (turn.CompletedAt > 0 && time.Since(time.Unix(turn.CompletedAt, 0)) > 30*time.Second || turn.StartedAt > 0 && time.Since(time.Unix(turn.StartedAt, 0)) > 4*time.Minute)
			if turn.Status == "failed" || turn.Status == "completed" || stopped {
				return "", true, errNoProjectReply
			}
			return "", true, nil
		}
	}
	return "", false, nil
}

func (s *appServer) waitProject(ref, text, answer string, accepted func() error) (string, error) {
	for answer == "" {
		time.Sleep(time.Second)
		var err error
		answer, _, err = s.projectReply(ref, text)
		if err != nil {
			return "", err
		}
	}
	if err := accepted(); err != nil {
		return "", err
	}
	return answer, nil
}
