package main

import (
	"path/filepath"
	"testing"
)

// In-memory delivery of real desktop actions. Does not touch a user's relay.
func TestBothPeers(t *testing.T) {
	for _, sender := range []string{"A", "B"} {
		t.Run(sender, func(t *testing.T) {
			other := map[string]string{"A": "B", "B": "A"}[sender]
			local, remote := testClient(t, sender), testClient(t, other)
			for _, app := range []*App{local, remote} {
				app.CLI = "ChatGPT 已登录"
				app.Ready = true
				app.acceptSync(Sync{Paired: true, Online: true})
				if err := app.arm("write", filepath.Dir(app.file)+string(filepath.Separator)+"Projects"); err != nil {
					t.Fatal(err)
				}
			}
			seq := 0
			deliver := func(c *App) Event {
				t.Helper()
				if len(c.db.Outbox) != 1 {
					t.Fatal("unexpected outbound count", len(c.db.Outbox))
				}
				m := c.db.Outbox[0]
				c.db.Outbox = nil
				seq++
				m.Seq = seq
				for _, app := range []*App{local, remote} {
					s := Sync{Paired: true, Online: true, Events: []Event{m}}
					app.acceptSync(s)
					app.acceptSync(s)
				}
				return m
			}
			one := func(yes, no *App, kind string) {
				t.Helper()
				if len(yes.queue) != 1 || len(no.queue) != 0 {
					t.Fatal("incorrect routing", kind, len(yes.queue), len(no.queue))
				}
				if job := <-yes.queue; job.Kind != kind {
					t.Fatal("wrong job", job.Kind)
				}
			}
			dispatch := func(kind string) Event {
				t.Helper()
				if _, err := local.action(Request{Op: "send", Kind: kind, Body: "local-only"}); err != nil {
					t.Fatal(err)
				}
				return deliver(local)
			}
			dispatch("chat")
			if len(local.queue)+len(remote.queue) != 0 {
				t.Fatal("plain chat started AI")
			}
			p := dispatch("plan")
			one(local, remote, "plan")
			local.emit("task", "peer request", p.UID)
			task := deliver(local)
			one(remote, local, "task")
			remote.emit("start", "accepted", task.UID)
			deliver(remote)
			remote.emit("result", "response", task.UID)
			deliver(remote)
			one(local, remote, "result")
			local.emit("review", "summary", task.UID)
			deliver(local)
			if len(local.queue)+len(remote.queue) != 0 {
				t.Fatal("summaries must not trigger execution")
			}
			direct := dispatch("task")
			one(remote, local, "task")
			remote.emit("result", "answer", direct.UID)
			deliver(remote)
			if len(local.queue)+len(remote.queue) != 0 {
				t.Fatal("direct request should stop at result")
			}
			if err := remote.arm("off", ""); err != nil {
				t.Fatal(err)
			}
			first := dispatch("task")
			if len(remote.queue) != 0 {
				t.Fatal("disabled peer picked up work")
			}
			if _, err := local.action(Request{Op: "decline", Parent: first.UID}); err == nil {
				t.Fatal("initiator declined own request")
			}
			if _, err := remote.action(Request{Op: "decline", Parent: first.UID}); err != nil {
				t.Fatal(err)
			}
			deliver(remote)
			second := dispatch("task")
			if _, err := remote.action(Request{Op: "cancel", Parent: second.UID}); err == nil {
				t.Fatal("recipient cancelled sender's request")
			}
			if _, err := local.action(Request{Op: "cancel", Parent: second.UID}); err != nil {
				t.Fatal(err)
			}
			deliver(local)
			if err := remote.arm("read", remote.Folder); err != nil {
				t.Fatal(err)
			}
			if _, err := remote.action(Request{Op: "accept", Parent: second.UID}); err == nil {
				t.Fatal("cancelled task accepted")
			}
			remote.acceptSync(Sync{})
			if remote.Mode != "off" {
				t.Fatal("unpaired peer still armed")
			}
		})
	}
}
