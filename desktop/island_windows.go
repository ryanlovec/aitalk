package main

import (
	"errors"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"math"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

type windowClass struct {
	Size, Style                                                        uint32
	Callback                                                           uintptr
	ClsExtra, WndExtra                                                 int32
	Instance, Icon, Cursor, Background, MenuName, ClassName, SmallIcon uintptr
}
type winMessage struct {
	Hwnd           uintptr
	ID             uint32
	WParam, LParam uintptr
	Time           uint32
	X, Y           int32
	Private        uint32
}

func openCodex(id string) error {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", "codex://threads/"+id)
	if err := cmd.Run(); err != nil {
		return errors.New("未找到 Codex 桌面端，请复制续聊命令")
	}
	return nil
}

func runIsland(origin, dir string) bool {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if _, e := webviewloader.GetAvailableCoreWebView2BrowserVersionString(""); e != nil {
		return false
	}
	user, gdi := syscall.NewLazyDLL("user32.dll"), syscall.NewLazyDLL("gdi32.dll")
	wm := func(name string, args ...uintptr) uintptr { v, _, _ := user.NewProc(name).Call(args...); return v }
	gfx := func(name string, args ...uintptr) uintptr { v, _, _ := gdi.NewProc(name).Call(args...); return v }
	if p := user.NewProc("SetThreadDpiAwarenessContext"); p.Find() == nil {
		p.Call(^uintptr(3))
	}
	ole := syscall.NewLazyDLL("ole32.dll")
	hr, _, _ := ole.NewProc("CoInitializeEx").Call(0, 2)
	if int32(hr) < 0 {
		return false
	}
	defer ole.NewProc("CoUninitialize").Call()
	browser := edge.NewChromium()
	browser.DataPath = filepath.Join(dir, "Window")
	browser.AdditionalBrowserArgs = []string{"--disable-background-networking", "--disable-features=msEdgeSidebarV2"}
	var hwnd uintptr
	var ready bool
	current := int32(-1)
	var animation islandMotion
	var backing islandBounds
	var frameWidth, frameHeight, screenWidth int
	var moving bool
	shape := func(width, height, corner int) {
		corner = min(corner, height/2)
		x := (frameWidth - width) / 2
		region := gfx("CreateRoundRectRgn", uintptr(x), 0, uintptr(x+width+1), uintptr(height+1), uintptr(2*corner), uintptr(2*corner))
		top := gfx("CreateRectRgn", uintptr(x), 0, uintptr(x+width), uintptr(corner))
		gfx("CombineRgn", region, region, top, 2)
		gfx("DeleteObject", top)
		if wm("SetWindowRgn", hwnd, region, 1) == 0 {
			gfx("DeleteObject", region)
		}
	}
	var resizing bool
	topmost := true
	apply := func() {
		if resizing {
			return
		}
		resizing = true
		defer func() { resizing = false }()
		now := time.Now()
		next := islandMode.Load()
		if current != next {
			screenWidth = int(wm("GetSystemMetrics", 0))
			displayH := int(wm("GetSystemMetrics", 1))
			dpi := int(wm("GetDpiForWindow", hwnd))
			px := func(n int) float64 { return float64((n*dpi + 48) / 96) }
			bounds := islandBounds{px(islandCapWidth), px(34), px(19)}
			switch next {
			case notifying:
				bounds = islandBounds{px(islandNoticeWidth), px(64), px(22)}
			case chatting:
				bounds = islandBounds{px(islandChatWidth), px(476), px(25)}
			case workspace:
				bounds = islandBounds{px(1180), px(816), px(23)}
			}
			bounds.width = min(bounds.width, float64(screenWidth)-px(20))
			bounds.height = min(bounds.height, float64(displayH)-px(62))
			animation.move(bounds, now, current < 0 || reducedMotion.Load())
			current = next
		}
		frame, active := animation.frame(now)
		if moving != active {
			moving = active
			if active {
				wm("SetTimer", hwnd, 1, 10, 0)
			} else {
				wm("SetTimer", hwnd, 1, 24, 0)
			}
		}
		view := animation.viewport(active)
		// When interrupted, keep the larger backing surface until the final tick.
		if active {
			view.width = max(view.width, backing.width)
			view.height = max(view.height, backing.height)
		}
		w, h := int(math.Round(view.width)), int(math.Round(view.height))
		changed := w != frameWidth || h != frameHeight
		if changed {
			frameWidth, frameHeight = w, h
			wm("SetWindowPos", hwnd, 0, uintptr((screenWidth-w)/2), 0, uintptr(w), uintptr(h), 0x0010|0x0100|0x0004)
			backing = view
		}
		shape(int(math.Round(frame.width)), int(math.Round(frame.height)), int(math.Round(frame.radius)))
		if ready && changed {
			browser.Resize()
			_ = browser.NotifyParentWindowPositionChanged()
			_ = browser.Show()
		}
	}
	callback := syscall.NewCallback(func(h uintptr, msg uint32, w, l uintptr) uintptr {
		switch msg {
		case 0x0113:
			if front := islandLayer(islandMode.Load(), editingText.Load()) != 0; ready && topmost != front {
				topmost = front
				order := ^uintptr(0)
				if !front {
					order = ^uintptr(1)
				}
				wm("SetWindowPos", hwnd, order, 0, 0, 0, 0, 0x0010|0x0001|0x0002)
			}
			if ready && (moving || current != islandMode.Load()) {
				apply()
			}
			return 0
		case 0x007e, 0x02e0:
			if ready && !resizing {
				current = -1
				frameWidth = 0
				apply()
			}
			return 0
		case 0x0007:
			if ready && current != collapsed {
				browser.Focus()
			}
		case 0x0010:
			if ready {
				browser.Eval("window.dispatchEvent(new Event('void-collapse'))")
				return 0
			}
		case 0x0002:
			wm("PostQuitMessage", 0)
			return 0
		}
		return wm("DefWindowProcW", h, uintptr(msg), w, l)
	})
	instance, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	name, _ := syscall.UTF16PtrFromString("VOIDControlIsland")
	title, _ := syscall.UTF16PtrFromString("VOID Control · 灵动岛")
	klass := windowClass{Callback: callback, Instance: instance, Cursor: wm("LoadCursorW", 0, 32512), Background: gfx("GetStockObject", 4), ClassName: uintptr(unsafe.Pointer(name))}
	klass.Size = uint32(unsafe.Sizeof(klass))
	if wm("RegisterClassExW", uintptr(unsafe.Pointer(&klass))) == 0 {
		return false
	}
	hwnd = wm("CreateWindowExW", 0x88, uintptr(unsafe.Pointer(name)), uintptr(unsafe.Pointer(title)), 0x82000000, 0, 0, islandCapWidth, 34, 0, 0, instance, 0)
	runtime.KeepAlive(name)
	runtime.KeepAlive(title)
	if hwnd == 0 {
		return false
	}
	apply()
	if !browser.Embed(hwnd) {
		wm("DestroyWindow", hwnd)
		return false
	}
	browser.SetBackgroundColour(7, 9, 13, 255)
	browser.Resize()
	browser.Navigate(origin + "/?island=1")
	ready = true
	wm("SetTimer", hwnd, 1, 24, 0)
	wm("ShowWindow", hwnd, 4)
	_ = browser.Show()
	wm("UpdateWindow", hwnd)
	var message winMessage
	for {
		ptr := uintptr(unsafe.Pointer(&message))
		if int32(wm("GetMessageW", ptr, 0, 0, 0)) <= 0 {
			break
		}
		wm("TranslateMessage", ptr)
		wm("DispatchMessageW", ptr)
	}
	browser.ShuttingDown()
	return true
}

func notifySound() { syscall.NewLazyDLL("user32.dll").NewProc("MessageBeep").Call(0x40) }
