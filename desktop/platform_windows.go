package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

type dataBlob struct {
	Size uint32
	Data *byte
}

func seal(b []byte) ([]byte, error)   { return protect(b, "CryptProtectData") }
func unseal(b []byte) ([]byte, error) { return protect(b, "CryptUnprotectData") }
func protect(b []byte, name string) ([]byte, error) {
	var dst dataBlob
	src := dataBlob{Size: uint32(len(b)), Data: &b[0]}
	fn := syscall.NewLazyDLL("crypt32.dll").NewProc(name)
	ok, _, err := fn.Call(uintptr(unsafe.Pointer(&src)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&dst)))
	if ok == 0 {
		return nil, err
	}
	defer syscall.LocalFree(syscall.Handle(unsafe.Pointer(dst.Data)))
	return append([]byte(nil), unsafe.Slice(dst.Data, dst.Size)...), nil
}
func findCLI() codexCLI {
	if p, e := exec.LookPath("codex.exe"); e == nil {
		return codexCLI{path: p}
	}
	files, _ := filepath.Glob(filepath.Join(os.Getenv("APPDATA"), "npm", "node_modules", "@openai", "codex", "node_modules", "@openai", "codex-win32-*", "vendor", "*", "bin", "codex.exe"))
	if len(files) > 0 {
		return codexCLI{path: files[0]}
	}
	return codexCLI{}
}
func prep(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func openRepository(url string) error {
	cmd := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url)
	prep(cmd)
	return cmd.Run()
}

func openWindow(url string) {
	for _, p := range []string{os.Getenv("ProgramFiles(x86)") + "/Microsoft/Edge/Application/msedge.exe", os.Getenv("ProgramFiles") + "/Google/Chrome/Application/chrome.exe"} {
		if _, e := os.Stat(p); e == nil {
			if exec.Command(p, "--app="+url, "--window-size=1150,780").Start() == nil {
				return
			}
		}
	}
	exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Start()
}
func alert(s string) {
	t, _ := syscall.UTF16PtrFromString(s)
	cap, _ := syscall.UTF16PtrFromString("VOID Control")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(t)), uintptr(unsafe.Pointer(cap)), 16)
}
