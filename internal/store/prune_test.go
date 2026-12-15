package store

import (
	"context"
	"testing"
	"time"

	"acp/internal/task"
)

func TestPruneEndedRemovesOldEndedTicketsOnly(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	dep := mk("T2", "r2")
	dep.Deps = []task.Dep{{On: "T1", Generation: 1}}
	err := s.Tx(ctx, func(tx *Tx) error {
		for _, tk := range []task.Ticket{mk("T1", "r1"), dep, mk("T3", "r3"), mk("T4", "r4")} {
			if _, _, err := tx.Submit(tk); err != nil {
				return err
			}
		}
		if err := tx.Move("T1", task.Queued, task.Dropped, "x"); err != nil {
			return err
		}
		return tx.Move("T3", task.Queued, task.Dropped, "x")
	})
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	s.Tx(ctx, func(tx *Tx) (e error) { ids, e = tx.PruneEnded(time.Now().Add(-time.Hour)); return })
	if len(ids) != 0 {
		t.Fatalf("pruned recent tickets: %v", ids)
	}
	s.Tx(ctx, func(tx *Tx) (e error) { ids, e = tx.PruneEnded(time.Now().Add(time.Hour)); return })
	if len(ids) != 1 || ids[0] != "T3" {
		t.Fatalf("want only T3 (T1 still has a live dependent, T4 is queued): %v", ids)
	}
	s.View(ctx, func(tx *Tx) error {
		if _, err := tx.Get("T3"); err != ErrNotFound {
			t.Errorf("T3 still present: %v", err)
		}
		if ev, _ := tx.Events("T3"); len(ev) != 0 {
			t.Errorf("events left: %v", ev)
		}
		if _, err := tx.Get("T1"); err != nil {
			t.Errorf("T1 removed: %v", err)
		}
		return nil
	})
}
