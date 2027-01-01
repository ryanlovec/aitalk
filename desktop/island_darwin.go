package main

import (
	"errors"
	"fmt"
	"math"
	"os/exec"
	"runtime"
	"structs"
	"time"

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
	fullFrame := objc.Send[nsRect](screen, sel("frame"))
	visibleFrame := objc.Send[nsRect](screen, sel("visibleFrame"))
	openInset := max(safe.Top, min(80., fullFrame.Origin.Y+fullFrame.Size.H-visibleFrame.Origin.Y-visibleFrame.Size.H))
	compactW, compactH := float64(islandCapWidth), 34.
	if safe.Top > 0 {
		full := objc.Send[nsRect](screen, sel("frame"))
		left := objc.Send[nsRect](screen, sel("auxiliaryTopLeftArea"))
		right := objc.Send[nsRect](screen, sel("auxiliaryTopRightArea"))
		gap := full.Size.W - left.Size.W - right.Size.W
		if gap < 120 || gap > 420 {
			gap = 236
		}
		compactW = gap + 124
		compactH = safe.Top + 6
	}
	geometry := func(mode int32) nsRect {
		primary := cls("NSScreen").Send(sel("screens")).Send(sel("firstObject"))
		area := objc.Send[nsRect](primary, sel("frame"))
		width, height := compactW, compactH
		switch mode {
		case notifying:
			width = max(compactW, islandNoticeWidth)
			height = 64 + safe.Top
		case chatting:
			width = islandChatWidth
			height = 476 + openInset
		case workspace:
			width = 1180
			height = 816 + openInset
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
	level := islandLayer(collapsed, false)
	panel.Send(sel("setLevel:"), level)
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
	// The outer native view clips a stable WKWebView. Its origin is at bottom left.
	clip := cls("NSView").Send(sel("alloc")).Send(sel("initWithFrame:"), nsFrame(0, 0, initial.Size.W, initial.Size.H))
	clip.Send(sel("setWantsLayer:"), true)
	panel.Send(sel("setContentView:"), clip)
	clip.Send(sel("addSubview:"), web)
	layer := clip.Send(sel("layer"))
	// Match the first page paint and any exposed pixels while the clip resizes.
	black := cls("NSColor").Send(sel("blackColor"))
	layer.Send(sel("setBackgroundColor:"), black.Send(sel("CGColor")))
	if objc.Send[bool](web, sel("respondsToSelector:"), sel("setUnderPageBackgroundColor:")) {
		web.Send(sel("setUnderPageBackgroundColor:"), black)
	}
	layer.Send(sel("setCornerRadius:"), 17.)
	layer.Send(sel("setMasksToBounds:"), true)
	layer.Send(sel("setMaskedCorners:"), 3)
	url := cls("NSURL").Send(sel("URLWithString:"), str(fmt.Sprintf("%s/?island=1&inset=%.0f&cap=%.0f&openInset=%.0f", origin, safe.Top, compactW, openInset)))
	req := cls("NSURLRequest").Send(sel("requestWithURL:"), url)
	web.Send(sel("loadRequest:"), req)
	current := int32(collapsed)
	target := initial
	size := islandBounds{initial.Size.W, initial.Size.H, 17}
	animation := islandMotion{to: size}
	backing := size
	ticks := 0
	moving := false
	var timer objc.ID
	update = func() {
		wanted := islandMode.Load()
		// Compact only above the menu bar. Use a regular key window when editing
		// so the system IME panel and dictation UI can appear over WebKit.
		if nextLevel := islandLayer(wanted, editingText.Load()); nextLevel != level {
			level = nextLevel
			panel.Send(sel("setLevel:"), level)
		}
		ticks++
		if !moving && current == wanted && ticks%90 != 0 {
			return
		}
		now := time.Now()
		if wanted != current || ticks%90 == 0 {
			next := geometry(wanted)
			if next != target || wanted != current {
				radius := min(24., next.Size.H/2)
				animation.move(islandBounds{next.Size.W, next.Size.H, radius}, now, current == wanted || reducedMotion.Load())
				target = next
				current = wanted
			} else if !moving {
				return
			}
		}
		frame, active := animation.frame(now)
		moving = active
		view := animation.viewport(active)
		if active {
			view.width = max(view.width, backing.width)
			view.height = max(view.height, backing.height)
		}
		backing = view
		w, h := math.Round(frame.width), math.Round(frame.height)
		x := target.Origin.X + (target.Size.W-w)/2
		y := target.Origin.Y + target.Size.H - h
		panel.Send(sel("setFrame:display:"), nsFrame(x, y, w, h), false)
		web.Send(sel("setFrame:"), nsFrame((w-view.width)/2, h-view.height, view.width, view.height))
		layer.Send(sel("setCornerRadius:"), frame.radius)
		panel.Send(sel("displayIfNeeded"))
		if !active && current == collapsed {
			panel.Send(sel("resignKeyWindow"))
		}
		if moving && timer != 0 {
			timer.Send(sel("setFireDate:"), cls("NSDate").Send(sel("dateWithTimeIntervalSinceNow:"), 1./60))
		}
	}
	timer = cls("NSTimer").Send(sel("scheduledTimerWithTimeInterval:target:selector:userInfo:repeats:"), .033, panel, sel("voidLayout:"), objc.ID(0), true)
	panel.Send(sel("orderFrontRegardless"))
	pool.Send(sel("drain"))
	app.Send(sel("run"))
	return true
}

func notifySound() { _ = exec.Command("/usr/bin/afplay", "/System/Library/Sounds/Pop.aiff").Run() }
