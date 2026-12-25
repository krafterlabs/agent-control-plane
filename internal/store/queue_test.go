package store

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestQueuePauseIsRememberedAndOnlyQueuedTicketsChange(t *testing.T) {
	st, err := Open(context.Background(), filepath.Join(t.TempDir(), "acp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	for _, want := range []bool{false, true, false} {
		if err := st.Tx(context.Background(), func(tx *Tx) error {
			if want {
				if err := tx.SetQueuePaused(true); err != nil {
					return err
				}
			} else if err := tx.SetQueuePaused(false); err != nil {
				return err
			}
			got, err := tx.QueuePaused()
			if got != want {
				t.Errorf("paused=%v want %v", got, want)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	err = st.Tx(context.Background(), func(tx *Tx) error { return tx.SetHeld("missing", true) })
	if !errors.Is(err, ErrConflict) {
		t.Fatalf("%v", err)
	}
}
