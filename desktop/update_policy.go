package main

import "time"

// Only this small allow-list is shared. Local filesystem and installer
// diagnostics stay on this device.
type clientReport struct {
	Version string `json:"version"`
	Auto    bool   `json:"auto"`
	Phase   string `json:"phase"`
	Target  string `json:"target,omitempty"`
}

const (
	releaseCheckInterval = 2 * time.Minute
	updateQuietPeriod    = 30 * time.Second
)

func (a *App) clientReport() clientReport {
	u := a.Update
	report := clientReport{Version: desktopVersion, Auto: !u.Disabled, Target: u.Available, Phase: "idle"}
	switch {
	case u.Installing:
		report.Phase = "installing"
	case u.Checking:
		report.Phase = "checking"
	case u.Ready && (!a.canAutoInstall() || u.Disabled):
		report.Phase = "waiting"
	case u.Ready:
		report.Phase = "ready"
	case a.blockedVersion != "":
		report.Phase, report.Target = "blocked", a.blockedVersion
	case u.Failed:
		report.Phase = "retry"
	case u.Checked > 0:
		report.Phase = "current"
	}
	return report
}

func (a *App) canAutoInstall() bool {
	return a.viewIdle && islandMode.Load() == collapsed && !editingText.Load() && !wantChat.Load() && a.idleForUpdate()
}

// The native process owns the timer. A hidden WebView can suspend JS timers.
// Its only role is to confirm the island is folded with no unsent draft.
func (a *App) updateDue(now time.Time) (check, install bool) {
	u := a.Update
	if u.Disabled || u.Installing || u.Checking {
		a.idleSince = time.Time{}
		return false, false
	}
	if !u.Ready {
		a.idleSince = time.Time{}
		interval := releaseCheckInterval
		// A paired client's report is a hint to recheck the signed GitHub
		// manifest. It never selects a URL, package or local permission.
		if a.blockedVersion == "" && a.Connected && a.Paired && a.Online && (newer(a.PeerVersion, desktopVersion) || newer(a.PeerTarget, desktopVersion)) {
			interval = 30 * time.Second
		}
		return u.Checked == 0 || now.Sub(time.UnixMilli(u.Checked)) >= interval, false
	}
	if !a.canAutoInstall() {
		a.idleSince = time.Time{}
		return false, false
	}
	if a.idleSince.IsZero() {
		a.idleSince = now
	}
	return false, now.Sub(a.idleSince) >= updateQuietPeriod
}

func (a *App) updateLoop() {
	time.Sleep(8 * time.Second)
	for {
		a.Lock()
		check, install := a.updateDue(time.Now())
		a.Unlock()
		if check {
			a.checkUpdate(false)
		} else if install {
			_, _ = a.updateAction(Request{Op: "installUpdate"})
		}
		time.Sleep(2 * time.Second)
	}
}
