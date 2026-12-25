package store

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"acp/internal/task"
)

func TestSchedulesRoundTrip(t *testing.T) {
	ctx := context.Background()
	s, err := Open(ctx, filepath.Join(t.TempDir(), "acp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	want := Schedule{Name: "n", Owner: "o", Last: "T1", Every: time.Hour, Next: time.UnixMilli(5000), Brief: task.Brief{Role: "implementer", Text: "x", Scope: task.Scope{Paths: []string{}}}}
	err = s.Tx(ctx, func(tx *Tx) error {
		if err := tx.PutSchedule(want); err != nil {
			return err
		}
		got, err := tx.Schedules()
		if err != nil || len(got) != 1 || got[0].Name != "n" || got[0].Every != time.Hour || !got[0].Next.Equal(want.Next) || got[0].Last != "T1" || got[0].Brief.Scope.Paths == nil {
			t.Fatalf("%+v %v", got, err)
		}
		moved := want
		moved.Next, moved.Error = time.UnixMilli(9000), "boom"
		if err := tx.UpdateSchedule(moved, want.Next); err != nil {
			return err
		}
		if got, _ := tx.Schedules(); got[0].Error != "boom" || !got[0].Next.Equal(moved.Next) {
			t.Fatalf("%+v", got)
		}
		if err := tx.DeleteSchedule("n"); err != nil {
			return err
		}
		if err := tx.UpdateSchedule(moved, moved.Next); err != nil {
			return err
		}
		if got, _ := tx.Schedules(); len(got) != 0 {
			t.Fatalf("a removed schedule came back: %+v", got)
		}
		if err := tx.DeleteSchedule("n"); err != nil {
			return err
		}
		return tx.DeleteSchedule("n")
	})
	if err == nil {
		t.Fatal("deleting a missing schedule must fail")
	}
}
