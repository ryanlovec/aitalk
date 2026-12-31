package main

import (
	"testing"
	"time"
)

func TestIslandResizing(t *testing.T) {
	now := time.Unix(1, 0)
	cap, chat, panel, notice := islandBounds{islandCapWidth, 34, 17}, islandBounds{islandChatWidth, 476, 25}, islandBounds{1180, 816, 23}, islandBounds{islandNoticeWidth, 64, 22}
	m := islandMotion{}
	m.move(cap, now, false)
	for _, dest := range []islandBounds{chat, panel, chat, cap, notice, panel, cap} {
		before, _ := m.frame(now)
		m.move(dest, now, false)
		if got, _ := m.frame(now); got != before {
			t.Fatal("jump before transition")
		}
		for i := 0; i <= 400; i += 8 {
			frame, moving := m.frame(now.Add(time.Duration(i) * time.Millisecond))
			view := m.viewport(moving)
			if frame.width > view.width || frame.height > view.height || frame.radius < 16 {
				t.Fatal("clipped content")
			}
			if frame.width < min(dest.width, before.width) || frame.width > max(dest.width, before.width) {
				t.Fatal("overshoot")
			}
			before = frame
		}
		now = now.Add(time.Second)
		if got, active := m.frame(now); active || got != dest {
			t.Fatal("transition did not finish")
		}
	}
	m.move(panel, now, false)
	mid := now.Add(110 * time.Millisecond)
	from, active := m.frame(mid)
	if !active || from == panel || from == cap {
		t.Fatal("missing intermediate state")
	}
	m.move(chat, mid, false)
	if got, _ := m.frame(mid); got != from {
		t.Fatal("interruption moved the visible edge")
	}
	m.move(cap, mid, true)
	if got, active := m.frame(mid); active || got != cap {
		t.Fatal("motion preference ignored")
	}
}
