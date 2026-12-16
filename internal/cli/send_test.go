package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"acp/internal/store"
	"acp/internal/task"
)

func TestSendQueuesUntilIdleAndTickDelivers(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	if code, _, errs := h.run("launch", "implementer", "--paths", "a", "--text", "do it"); code != ExitOK {
		t.Fatalf("launch %d %q", code, errs)
	}
	st := ledger(t, h)
	var tk task.Ticket
	st.View(context.Background(), func(tx *store.Tx) error {
		ts, err := tx.List(task.Running)
		if len(ts) == 1 {
			tk = ts[0]
		}
		return err
	})
	code, out, errs := h.run("send", tk.ID, "use", "the", "v2", "API")
	if code != ExitOK || !strings.Contains(out, "queued") || !strings.Contains(out, "idle") {
		t.Fatalf("send %d %q %q", code, out, errs)
	}
	ms := sentMessages(t, st, tk.ID)
	if len(ms) != 1 || ms[0].Text != "use the v2 API" || ms[0].State != "pending" {
		t.Fatalf("%+v", ms)
	}
	st.Tx(context.Background(), func(tx *store.Tx) error {
		return tx.PutActivity(store.ActivityRow{Ticket: tk.ID, Attempt: tk.Attempt, State: "idle", Event: "turn-end", TS: time.Now()})
	})
	if code, out, errs := h.run("tick"); code != ExitOK || !strings.Contains(out, "launched") {
		t.Fatalf("tick %d %q %q", code, out, errs)
	}
	if ms := sentMessages(t, st, tk.ID); ms[0].State == "pending" {
		t.Fatalf("tick did not attempt delivery: %+v", ms)
	}
}

func TestSendRefusals(t *testing.T) {
	h := newHarness(t)
	if code, _, _ := h.run("send"); code != ExitUsage {
		t.Fatalf("no args: %d", code)
	}
	if code, _, _ := h.run("send", "T1"); code != ExitUsage {
		t.Fatalf("no message: %d", code)
	}
	if code, _, errs := h.run("send", "T1", "hi"); code != ExitError || !strings.Contains(errs, "orchestrator") {
		t.Fatalf("unenrolled sender: %d %q", code, errs)
	}
	h.run("role", "orchestrator")
	h.run("launch", "implementer", "--paths", "a", "--text", "do it")
	st := ledger(t, h)
	var id string
	st.View(context.Background(), func(tx *store.Tx) error {
		ts, err := tx.List(task.Running)
		if len(ts) == 1 {
			id = ts[0].ID
		}
		return err
	})
	if code, _, errs := h.run("send", id, "bad\x1b[2Jtext"); code != ExitError || !strings.Contains(errs, "control character") || strings.Contains(errs, "\x1b") {
		t.Fatalf("escape accepted or echoed: %d %q", code, errs)
	}
	code, out, _ := h.run("send", "--json", id, "ok")
	var j struct {
		Ticket  string `json:"ticket"`
		Message int64  `json:"message"`
		State   string `json:"state"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &j) != nil || j.Ticket != id || j.Message == 0 || j.State != "pending" {
		t.Fatalf("json %d %q", code, out)
	}
}

func sentMessages(t *testing.T, st *store.Store, id string) []store.MessageRow {
	t.Helper()
	var ms []store.MessageRow
	if err := st.View(context.Background(), func(tx *store.Tx) (err error) { ms, err = tx.Messages(id); return }); err != nil {
		t.Fatal(err)
	}
	return ms
}
