package main

import (
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"time"
)

const (
	islandCapWidth    = 192
	islandChatWidth   = 484
	islandNoticeWidth = 344
)

const (
	collapsed int32 = iota
	chatting
	workspace
	notifying
)

var islandMode atomic.Int32
var reducedMotion atomic.Bool
var wantChat atomic.Bool
var editingText atomic.Bool

func islandLayer(mode int32, editing bool) int {
	if mode == collapsed || mode == notifying {
		return 26
	}
	if editing {
		return 0
	}
	return 3
}

// Only fixed UI states are accepted, never raw native window commands.
func (a *App) localAction(x Request) (any, error) {
	switch x.Op {
	case "reopen":
		wantChat.Store(true)
		return true, nil
	case "editing":
		editingText.Store(x.Mode == "on")
		return true, nil
	case "layout":
		a.Lock()
		defer a.Unlock()
		reducedMotion.Store(x.Kind == "instant")
		switch x.Mode {
		case "mini":
			editingText.Store(false)
			islandMode.Store(collapsed)
		case "chat":
			islandMode.Store(chatting)
		case "alert":
			islandMode.Store(notifying)
		case "panel":
			islandMode.Store(workspace)
		default:
			return nil, errors.New("未知的面板状态")
		}
		a.viewIdle = x.Mode == "mini" && x.Idle
		if !a.viewIdle {
			a.idleSince = time.Time{}
		}
		return true, nil
	case "read":
		a.Lock()
		defer a.Unlock()
		if err := a.requireSpace(x.Workspace); err != nil {
			return nil, err
		}
		return true, a.readInbox(x.Mode, x.Through)
	case "mute":
		a.Lock()
		defer a.Unlock()
		a.Muted = x.Mode == "on"
		a.db.Muted = a.Muted
		return true, a.save()
	case "peek":
		a.Lock()
		defer a.Unlock()
		n := 0
		for _, v := range a.Issues {
			if v.Status != "done" {
				n++
			}
		}
		return map[string]any{"Workspace": a.currentSpace(), "Expand": wantChat.Swap(false), "Connected": a.Connected, "paired": a.Paired, "online": a.Online, "Working": a.Chat.Working || a.Project.Working || a.Busy != "" || a.PeerBusy && a.Online, "Count": n, "Alert": a.Alert, "NewChat": a.NewChat, "NewIssues": a.NewIssues, "Role": a.Role, "Update": a.Update, "CanUpdate": a.idleForUpdate()}, nil
	case "ask":
		return true, a.beginConversation(x.Workspace, x.Body, false)
	case "reloadChat":
		return true, a.beginConversation(x.Workspace, "", true)
	case "stopChat":
		a.Lock()
		defer a.Unlock()
		if a.chatCancel != nil {
			a.chatCancel()
		}
		return true, nil
	case "continue":
		a.Lock()
		id, busy := a.db.Thread, a.Chat.Working
		a.Unlock()
		if busy {
			return nil, errors.New("请等待本轮完成后再继续")
		}
		if !threadPattern.MatchString(id) {
			return nil, errors.New("先在灵动岛发送第一条消息")
		}
		return true, openCodex(id)
	case "autoFeedback":
		a.Lock()
		defer a.Unlock()
		a.db.NoFeedback = x.Mode != "on"
		if a.db.NoFeedback {
			a.chatLocalOnly = true
		}
		a.Chat.AutoFeedback = !a.db.NoFeedback
		return true, a.save()
	case "addIssue":
		a.Lock()
		defer a.Unlock()
		if err := a.requireSpace(x.Workspace); err != nil {
			return nil, err
		}
		return true, a.postIssueLocked(strings.TrimSpace(x.Body))
	case "issueState":
		a.Lock()
		defer a.Unlock()
		return true, a.changeIssue(x.Parent, x.Mode)
	}
	return nil, errors.New("操作不可用")
}

func expandExisting(origin string) {
	req, _ := http.NewRequest("POST", origin+"/local", strings.NewReader(`{"op":"reopen"}`))
	req.Header.Set("X-Void-Control", "1")
	req.Header.Set("Origin", origin)
	req.Header.Set("Content-Type", "application/json")
	if resp, err := client.Do(req); err == nil {
		resp.Body.Close()
	}
}
