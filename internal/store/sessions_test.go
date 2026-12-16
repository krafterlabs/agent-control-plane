package store

import (
	"context"
	"reflect"
	"testing"
)

func TestSessionsListsEveryRoleInEnrollmentOrder(t *testing.T) {
	s, _ := open(t)
	want := []Session{
		{ID: "ext-2", Role: "orchestrator", Locator: "pid:2", Birth: "2:20"},
		{ID: "run-T1", Role: "implementer", Locator: "%1", Birth: "3:30", Attempt: "att-1"},
		{ID: "ext-1", Role: "driver", Locator: "pid:1", Birth: "1:10"},
	}
	var got []Session
	err := s.Tx(context.Background(), func(tx *Tx) (err error) {
		for _, x := range want {
			if err := tx.PutSession(x); err != nil {
				return err
			}
		}
		got, err = tx.Sessions()
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
