package cli

import (
	"context"
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"acp/internal/store"
)

func TestReworkTextUnchanged(t *testing.T) {
	h := newHarness(t)
	id := runningTicket(t, h, "parser")
	if code, _, errs := h.run("close", id, "--failed", "--reason", "x"); code != ExitOK {
		t.Fatalf("close: %d %q", code, errs)
	}
	code, out, errs := h.run("rework", id)
	if code != ExitOK || out != "reworking parser; dependents were invalidated\n" || errs != "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

func TestReworkJSON(t *testing.T) {
	h := newHarness(t)
	id := runningTicket(t, h, "parser")
	if code, _, errs := h.run("close", id, "--failed", "--reason", "x"); code != ExitOK {
		t.Fatalf("close: %d %q", code, errs)
	}
	code, out, errs := h.run("rework", "--json", id)
	st := ledger(t, h)
	var state string
	if err := st.View(context.Background(), func(tx *store.Tx) error {
		tk, err := tx.Get(id)
		state = string(tk.State)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var got struct {
		Ticket string `json:"ticket"`
		Action string `json:"action"`
		State  string `json:"state"`
	}
	if code != ExitOK || errs != "" || json.Unmarshal([]byte(out), &got) != nil || got.Ticket != id || got.Action != "rework" || got.State != state || state == "" {
		t.Fatalf("%d %q %q state %q", code, out, errs, state)
	}
}

func TestQuotaAndStateReportTheSameQuotaRows(t *testing.T) {
	h, home, _ := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	claudeCache(t, home, time.Now().Add(-time.Minute), 62, 57)
	code, out, errs := h.run("quota", "--json")
	if code != ExitOK {
		t.Fatal(errs)
	}
	var quota []map[string]any
	if err := json.Unmarshal([]byte(out), &quota); err != nil {
		t.Fatal(err)
	}
	code, out, errs = h.run("state", "--json")
	if code != ExitOK {
		t.Fatal(errs)
	}
	var state struct {
		Quota []map[string]any `json:"quota"`
	}
	if err := json.Unmarshal([]byte(out), &state); err != nil {
		t.Fatal(err)
	}
	if len(quota) != 2 || !reflect.DeepEqual(quota, state.Quota) {
		t.Fatalf("quota %v\nstate %v", quota, state.Quota)
	}
}
