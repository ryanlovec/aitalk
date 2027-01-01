package main

import (
	"errors"
	"testing"
	"time"
)

func TestUpdatePolicy(t *testing.T) {
	a := testClient(t, "B")
	islandMode.Store(collapsed)
	now := time.Now()
	assert := func(at time.Time, check, install bool) {
		t.Helper()
		c, i := a.updateDue(at)
		if c != check || i != install {
			t.Fatalf("check,install=%v,%v expected %v,%v", c, i, check, install)
		}
	}
	assert(now, true, false)
	a.Update.Checked = now.UnixMilli()
	assert(now.Add(time.Minute), false, false)
	assert(now.Add(releaseCheckInterval), true, false)
	a.acceptSync(Sync{Online: true, Paired: true, PeerMode: "write", PeerVersion: "8.0.0", PeerAutoUpdate: true, PeerUpdate: "current", PeerSeen: 12})
	state := a.snapshot()
	if state.PeerMode != "write" || state.PeerVersion != "8.0.0" || state.PeerSeen != 12 || state.PeerUpdate != "current" || !state.PeerAutoUpdate {
		t.Fatal("missing peer info")
	}
	assert(now.Add(20*time.Second), false, false)
	assert(now.Add(31*time.Second), true, false)
	a.PeerVersion = "1.0.0/ignored"
	assert(now.Add(31*time.Second), false, false)
	a.PeerVersion = desktopVersion
	a.PeerTarget = "8.0.1"
	assert(now.Add(31*time.Second), true, false)
	a.Online = false
	assert(now.Add(31*time.Second), false, false)
	a.Update.Ready = true
	a.Update.Available = "8.0.1"
	// A draft may keep the downloaded build waiting for hours. We should
	// still discover newer releases, without reinstalling the current target.
	assert(now.Add(time.Hour), true, false)
	a.Online = true
	assert(now.Add(31*time.Second), false, false)
	a.PeerTarget = "8.0.2"
	assert(now.Add(31*time.Second), true, false)
	a.PeerTarget = a.Update.Available
	a.Online = false
	_, _ = a.action(Request{Op: "layout", Mode: "mini", Idle: true})
	assert(now, false, false)
	assert(now.Add(29*time.Second), false, false)
	assert(now.Add(updateQuietPeriod), false, true)
	_, _ = a.action(Request{Op: "layout", Mode: "mini", Idle: false})
	assert(now.Add(31*time.Second), false, false)
	if _, err := a.action(Request{Op: "installUpdate"}); err == nil {
		t.Fatal("draft guard")
	}
	_, _ = a.action(Request{Op: "layout", Mode: "mini", Idle: true})
	assert(now.Add(32*time.Second), false, false)
	a.Busy = "working"
	assert(now.Add(63*time.Second), false, false)
	a.Busy = ""
	assert(now.Add(80*time.Second), false, false)
	a.Online = true
	a.PeerBusy = true
	assert(now.Add(120*time.Second), true, false)
	a.Update.Checked = now.Add(120 * time.Second).UnixMilli()
	a.PeerBusy = false
	assert(now.Add(121*time.Second), false, false)
	assert(now.Add(151*time.Second), false, true)
	a.Update.Disabled = true
	assert(now.Add(152*time.Second), false, false)
	if a.clientReport().Auto {
		t.Fatal("unexpected automatic install")
	}
	a.Update = UpdateStatus{}
	a.acceptSync(Sync{Paired: true, Online: true, PeerMode: "read"})
	if a.snapshot().PeerVersion != "" || a.PeerMode != "read" {
		t.Fatal("stale version presented as live")
	}
}

func TestRefreshVerifiedUpdate(t *testing.T) {
	a := testClient(t, "B")
	a.Update.Ready, a.Update.Available = true, "8.0.1"
	a.download = packageDownload{index: releaseIndex{Version: "8.0.1"}, data: []byte("old")}
	if a.releaseFloor(false) != "8.0.1" || a.releaseFloor(true) != "8.0.1" {
		t.Fatal("would download an already verified release")
	}
	for _, p := range []packageDownload{{}, {index: releaseIndex{Version: "8.0.0"}, data: []byte("older")}} {
		a.finishUpdateCheck(p, nil, false, "ready")
	}
	a.finishUpdateCheck(packageDownload{}, errors.New("offline"), false, "ready")
	if !a.Update.Ready || a.Update.Message != "ready" || a.Update.Available != "8.0.1" || string(a.download.data) != "old" {
		t.Fatal("lost verified update during a failed or stale check")
	}
	a.finishUpdateCheck(packageDownload{index: releaseIndex{Version: "8.0.2"}, data: []byte("new")}, nil, false, "ready")
	if !a.Update.Ready || a.Update.Available != "8.0.2" || string(a.download.data) != "new" {
		t.Fatal("newer verified update did not replace waiting release")
	}
}

func TestUpdateReport(t *testing.T) {
	a := testClient(t, "A")
	a.viewIdle = true
	expect := func(phase string) {
		t.Helper()
		r := a.clientReport()
		if r.Version != desktopVersion || !r.Auto || r.Phase != phase {
			t.Fatal(r)
		}
	}
	expect("idle")
	a.Update.Checking = true
	expect("checking")
	a.Update.Checking = false
	a.Update.Checked = time.Now().UnixMilli()
	expect("current")
	a.Update.Failed = true
	expect("retry")
	a.blockedVersion = "1.3.0"
	expect("blocked")
	a.blockedVersion = ""
	a.Update.Ready = true
	a.Update.Failed = false
	a.Chat.Working = true
	expect("waiting")
	a.Chat.Working = false
	expect("ready")
	a.Update.Installing = true
	expect("installing")
}

func TestDirectMessageFeedback(t *testing.T) {
	a := testClient(t, "B")
	a.Ready = true
	a.Paired = true
	a.Events = []Event{
		{Seq: 1, Kind: "task", Sender: "A", Body: "打字时中文选词框被挡住", UID: randomID()},
		{Seq: 2, Kind: "task", Sender: "A", Parent: "auto-plan", Body: "内部建议", UID: randomID()},
		{Seq: 3, Kind: "result", Sender: "B", Body: "内部回复", UID: randomID()},
	}
	p := a.projectHistory(3)
	if len(p.feedbackCandidates) != 1 || p.feedbackCandidates[0].Seq != 1 {
		t.Fatal("only direct input may create a feedback card")
	}
	a.projectFeedback("反馈 #1｜中文选词框被挡住\n反馈 #2｜内部建议\n反馈 #3｜内部回复", a.Events)
	if len(a.db.Outbox) != 1 || a.db.Outbox[0].UID != feedbackPrefix+a.Events[0].UID {
		t.Fatal("wrong feedback source")
	}
}
