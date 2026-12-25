package store

import (
	"context"
	"path/filepath"
	"testing"

	"acp/internal/task"
)

func TestGoalIsKeptWithItsTicket(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "acp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	err = s.Tx(ctx, func(tx *Tx) error {
		tk, _, err := tx.Submit(task.Ticket{ID: "T1", Receipt: "r", Brief: task.Brief{Role: "implementer", Goal: "ship v1"}})
		if err != nil {
			return err
		}
		got, err := tx.Get(tk.ID)
		if got.Brief.Goal != "ship v1" {
			t.Fatalf("%q", got.Brief.Goal)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}
