package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestAdapterProtocol(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "fixture.go")
	src := `package main
import("io";"os";"strings";"fmt")
func main(){
 text,_:=io.ReadAll(os.Stdin)
 if !strings.Contains(string(text),"本地接口自检") || !strings.Contains(strings.Join(os.Args," "),"--sandbox read-only") {os.Exit(1)}
 if strings.Contains(strings.Join(os.Args," "),"--ephemeral") {os.Exit(2)}
 fmt.Println("{\"type\":\"thread.started\",\"thread_id\":\"fixture-thread-199\"}")
 fmt.Println("{\"type\":\"item.completed\",\"item\":{\"type\":\"agent_message\",\"text\":\"格式正确\"}}")
}`
	if e := os.WriteFile(file, []byte(src), 0600); e != nil {
		t.Fatal(e)
	}
	bin := filepath.Join(dir, "fixture")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if raw, err := exec.Command("go", "build", "-trimpath", "-o", bin, file).CombinedOutput(); err != nil {
		t.Fatal(string(raw))
	}
	old := cliPath
	cliPath = bin
	defer func() { cliPath = old }()
	a := testClient(t, "B")
	a.Paired = true
	a.Folder = dir
	ctx, stop := context.WithTimeout(context.Background(), time.Second*10)
	defer stop()
	out, err := a.runCodex(ctx, dir, "read", Event{Kind: "task", UID: "event-1", Body: "本地接口自检"}, "")
	if a.db.TaskThreads["event-1"].Thread != "fixture-thread-199" {
		t.Fatal("missing task thread", err)
	}
	if err != nil || out != "格式正确" {
		t.Fatal(err, out)
	}
}
