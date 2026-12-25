package scheduler

import (
	"errors"
	"testing"

	"acp/internal/store"
	"acp/internal/task"
)

func TestHandoverMovesTicketsOnlyFromAnEndedOwnerToALiveOrchestrator(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "old")
	err := e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		for _, s := range []store.Session{{ID: "old", Role: "orchestrator"}, {ID: "new", Role: "orchestrator"}, {ID: "w", Role: "worker"}} {
			if err := tx.PutSession(s); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	states := func(m map[string]string) func(store.Session) string {
		return func(s store.Session) string { return m[s.ID] }
	}
	ok := states(map[string]string{"old": "ended", "new": "live", "w": "live"})
	for name, tc := range map[string]struct {
		to    string
		state func(store.Session) string
	}{
		"unknown target":    {"nobody", ok},
		"worker target":     {"w", ok},
		"ended target":      {"new", states(map[string]string{"old": "ended", "new": "ended"})},
		"live old owner":    {"new", states(map[string]string{"old": "live", "new": "live"})},
		"unknown old owner": {"new", states(map[string]string{"old": "unknown", "new": "live"})},
	} {
		if err := e.s.Handover(ctx, tk.ID, tc.to, tc.state); !errors.Is(err, ERR_HANDOVER) {
			t.Errorf("%s: %v", name, err)
		}
		if got := get(t, e, tk.ID).Owner; got != "old" {
			t.Fatalf("%s: owner %q", name, got)
		}
	}
	if err := e.s.Handover(ctx, tk.ID, "new", ok); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, tk.ID).Owner; got != "new" {
		t.Fatalf("owner %q", got)
	}
}
