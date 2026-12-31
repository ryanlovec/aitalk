package main

import (
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"structs"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

func init() { runtime.LockOSThread() }

type nsPoint struct {
	_    structs.HostLayout
	X, Y float64
}
type nsSize struct {
	_    structs.HostLayout
	W, H float64
}
type nsRect struct {
	_      structs.HostLayout
	Origin nsPoint
	Size   nsSize
}
type nsInsets struct {
	_                        structs.HostLayout
	Top, Left, Bottom, Right float64
}

func nsFrame(x, y, w, h float64) nsRect {
	return nsRect{Origin: nsPoint{X: x, Y: y}, Size: nsSize{W: w, H: h}}
}
func openCodex(id string) error {
	if err := exec.Command("/usr/bin/open", "codex://threads/"+id).Run(); err != nil {
		return errors.New("无法打开 Codex，请复制续聊命令")
	}
	return nil
}

// Cocoa owns the main thread. On Apple Silicon Go passes the AppKit geometry
// values as homogeneous float aggregates. No system-wide input hooks are used.
func runIsland(origin, _ string) bool {
	for _, name := range []string{"Cocoa", "WebKit"} {
		if _, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_LAZY|purego.RTLD_GLOBAL); err != nil {
			return false
		}
	}
	sel := objc.RegisterName
	cls := func(name string) objc.ID { return objc.ID(objc.GetClass(name)) }
	str := func(s string) objc.ID { return cls("NSString").Send(sel("stringWithUTF8String:"), s) }
	pool := cls("NSAutoreleasePool").Send(sel("new"))
	app := cls("NSApplication").Send(sel("sharedApplication"))
	app.Send(sel("setActivationPolicy:"), 1)
	var panel, web objc.ID
	var update func()
	panelClass, err := objc.RegisterClass("VoidIslandPanel", objc.GetClass("NSPanel"), nil, nil, []objc.MethodDef{
		{Cmd: sel("canBecomeKeyWindow"), Fn: func(_ objc.ID, _ objc.SEL) bool { return true }},
		{Cmd: sel("voidLayout:"), Fn: func(_ objc.ID, _ objc.SEL, _ objc.ID) {
			if update != nil {
				update()
			}
		}},
	})
	if err != nil {
		return false
	}
	screen := cls("NSScreen").Send(sel("screens")).Send(sel("firstObject"))
	if screen == 0 {
		return false
	}
	safe := objc.Send[nsInsets](screen, sel("safeAreaInsets"))
	compactW, compactH := 208., 34.
	if safe.Top > 0 {
		full := objc.Send[nsRect](screen, sel("frame"))
		left := objc.Send[nsRect](screen, sel("auxiliaryTopLeftArea"))
		right := objc.Send[nsRect](screen, sel("auxiliaryTopRightArea"))
		gap := full.Size.W - left.Size.W - right.Size.W
		if gap < 120 || gap > 420 {
			gap = 236
		}
		compactW = gap + 140
		compactH = safe.Top + 6
	}
	geometry := func(mode int32) nsRect {
		primary := cls("NSScreen").Send(sel("screens")).Send(sel("firstObject"))
		area := objc.Send[nsRect](primary, sel("frame"))
		width, height := compactW, compactH
		switch mode {
		case notifying:
			width = max(compactW, 358)
			height = 64 + safe.Top
		case chatting:
			width = 516
			height = 476 + safe.Top
		case workspace:
			width = 1180
			height = 816 + safe.Top
		}
		width = min(area.Size.W-16, width)
		height = min(area.Size.H-64, height)
		return nsFrame(area.Origin.X+(area.Size.W-width)/2, area.Origin.Y+area.Size.H-height, width, height)
	}
	initial := geometry(collapsed)
	panel = objc.ID(panelClass).Send(sel("alloc")).Send(sel("initWithContentRect:styleMask:backing:defer:"), initial, 0, 2, false)
	if panel == 0 {
		return false
	}
	panel.Send(sel("setTitle:"), str("VOID Control · 灵动岛"))
	panel.Send(sel("setHidesOnDeactivate:"), false)
	panel.Send(sel("setReleasedWhenClosed:"), false)
	panel.Send(sel("setLevel:"), 26)
	panel.Send(sel("setCollectionBehavior:"), 1|16|256)
	panel.Send(sel("setOpaque:"), false)
	panel.Send(sel("setBackgroundColor:"), cls("NSColor").Send(sel("clearColor")))
	panel.Send(sel("setHasShadow:"), true)
	panel.Send(sel("setMovable:"), false)
	panel.Send(sel("setAcceptsMouseMovedEvents:"), true)
	cfg := cls("WKWebViewConfiguration").Send(sel("new"))
	web = cls("WKWebView").Send(sel("alloc")).Send(sel("initWithFrame:configuration:"), nsFrame(0, 0, initial.Size.W, initial.Size.H), cfg)
	if web == 0 {
		return false
	}
	web.Send(sel("setAutoresizingMask:"), 2|16)
	web.Send(sel("setWantsLayer:"), true)
	panel.Send(sel("setContentView:"), web)
	layer := web.Send(sel("layer"))
	layer.Send(sel("setCornerRadius:"), 18.)
	layer.Send(sel("setMasksToBounds:"), true)
	// The flipped web view uses the two bottom corners.
	layer.Send(sel("setMaskedCorners:"), 12)
	url := cls("NSURL").Send(sel("URLWithString:"), str(fmt.Sprintf("%s/?island=1&inset=%.0f", origin, safe.Top)))
	req := cls("NSURLRequest").Send(sel("requestWithURL:"), url)
	web.Send(sel("loadRequest:"), req)
	current := int32(collapsed)
	ticks := 0
	update = func() {
		wanted := islandMode.Load()
		ticks++
		if current == wanted && ticks%50 != 0 {
			return
		}
		frame := geometry(wanted)
		if current == wanted && frame == initial {
			return
		}
		current = wanted
		initial = frame
		panel.Send(sel("setFrame:display:"), frame, true)
		if wanted == collapsed {
			panel.Send(sel("resignKeyWindow"))
		}
	}
	cls("NSTimer").Send(sel("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"), .05, panel, sel("voidLayout:"), objc.ID(0), true)
	panel.Send(sel("orderFrontRegardless"))
	pool.Send(sel("drain"))
	app.Send(sel("run"))
	return true
}

func notifySound() { _ = exec.Command("/usr/bin/afplay", "/System/Library/Sounds/Pop.aiff").Run() }
