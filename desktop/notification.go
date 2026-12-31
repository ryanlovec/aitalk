package main

import (
	"strings"
	"time"
)

type HeadsUp struct {
	Seq          int
	Sender, Kind string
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
	if category(ev) == "issues" {
		if ev.Seq <= a.db.ReadIssues {
			return
		}
		a.NewIssues++
	} else {
		if ev.Seq <= a.db.ReadChat {
			return
		}
		a.NewChat++
	}
	if !a.caughtUp {
		return
	}
	a.Alert = HeadsUp{Seq: ev.Seq, Sender: ev.Sender, Kind: ev.Kind, At: time.Now().UnixMilli()}
	if !a.Muted && time.Since(a.lastTone) > 3500*time.Millisecond {
		a.lastTone = time.Now()
		go notifySound()
	}
}
func (a *App) readInbox(view string, through int) error {
	if through <= 0 || through > a.last() {
		return nil
	}
	if view == "issues" {
		if through <= a.db.ReadIssues {
			return nil
		}
		a.db.ReadIssues = through
		a.NewIssues = 0
	} else {
		if through <= a.db.ReadChat {
			return nil
		}
		a.db.ReadChat = through
		a.NewChat = 0
	}
	for _, e := range a.Events {
		if e.Seq > through && e.Sender != a.Role && notifiable(e) && category(e) == view {
			if view == "issues" {
				a.NewIssues++
			} else {
				a.NewChat++
			}
		}
	}
	if a.Alert.Seq <= through && category(Event{Kind: a.Alert.Kind}) == view {
		a.Alert = HeadsUp{}
	}
	return a.save()
}
