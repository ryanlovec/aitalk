package main

import (
	"strings"
	"time"
)

type HeadsUp struct {
	Seq          int
	Sender, Kind string
	Workspace    string
	At           int64
}
type Inbox struct {
	NewChat, NewIssues int
	Alert              HeadsUp
	Muted              bool
}

func category(e Event) string {
	if strings.HasPrefix(e.Kind, "issue") {
		return "issues"
	}
	return "chat"
}
func notifiable(e Event) bool {
	switch e.Kind {
	case "chat", "task", "result", "review", "decline", "cancel", "error", "issue", "issue_state":
		return true
	}
	return false
}
func (a *App) receiveNotice(ev Event) {
	if ev.Sender == a.Role || !notifiable(ev) {
		return
	}
	id := eventSpace(ev)
	b, counters := a.db.Spaces[id], a.unread[id]
	if category(ev) == "issues" {
		if ev.Seq <= b.ReadIssues {
			return
		}
		a.NewIssues++
		counters.NewIssues++
	} else {
		if ev.Seq <= b.ReadChat {
			return
		}
		a.NewChat++
		counters.NewChat++
	}
	if !a.caughtUp {
		return
	}
	a.Alert = HeadsUp{Seq: ev.Seq, Workspace: id, Sender: ev.Sender, Kind: ev.Kind, At: time.Now().UnixMilli()}
	if !a.Muted && time.Since(a.lastTone) > 3500*time.Millisecond {
		a.lastTone = time.Now()
		go notifySound()
	}
}
func (a *App) resetInbox() {
	a.Inbox = Inbox{Muted: a.db.Muted}
	a.focus = make(map[string]string)
	for _, info := range workspaces {
		a.unread[info.ID] = &Inbox{}
		b := a.db.Spaces[info.ID]
		b.ReadChat, b.ReadIssues = 0, 0
	}
	a.db.ReadChat, a.db.ReadIssues = 0, 0
}

func (a *App) readInbox(view string, through int) error {
	if through <= 0 || through > a.last() {
		return nil
	}
	id := a.currentSpace()
	b, counters := a.db.Spaces[id], a.unread[id]
	cursor, count, total := &b.ReadChat, &counters.NewChat, &a.NewChat
	if view == "issues" {
		cursor, count, total = &b.ReadIssues, &counters.NewIssues, &a.NewIssues
	} else if view != "chat" {
		return nil
	}
	if through <= *cursor {
		return nil
	}
	*cursor = through
	*total -= *count
	*count = 0
	for _, e := range a.Events {
		if e.Seq > through && eventSpace(e) == id && e.Sender != a.Role && notifiable(e) && category(e) == view {
			*count++
		}
	}
	*total += *count
	if id == defaultSpace {
		a.db.ReadChat, a.db.ReadIssues = b.ReadChat, b.ReadIssues
	}
	if a.Alert.Workspace == id && a.Alert.Seq <= through && category(Event{Kind: a.Alert.Kind}) == view {
		a.Alert = HeadsUp{}
	}
	return a.save()
}
