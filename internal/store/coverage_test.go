package store

import (
	"context"
	"errors"
	"testing"
	"time"

	"acp/internal/task"
)

func TestSessionLookups(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	s.Tx(ctx, func(tx *Tx) error {
		tx.PutSession(Session{ID: "s1", Role: "driver", Locator: "%1", Birth: "100", Attempt: "a1"})
		tx.PutSession(Session{ID: "s2", Role: "driver", Locator: "%2", Birth: "200", Attempt: ""})
		return tx.PutSession(Session{ID: "s1", Role: "worker", Locator: "%1", Birth: "100", Attempt: "a1"})
	})
	cases := []struct {
		name   string
		get    func(*Tx) (Session, error)
		wantID string
		miss   bool
	}{
		{"birth", func(tx *Tx) (Session, error) { return tx.SessionByBirth("100") }, "s1", false},
		{"birth miss", func(tx *Tx) (Session, error) { return tx.SessionByBirth("9") }, "", true},
		{"attempt", func(tx *Tx) (Session, error) { return tx.SessionByAttempt("a1") }, "s1", false},
		{"attempt miss", func(tx *Tx) (Session, error) { return tx.SessionByAttempt("zz") }, "", true},
		{"attempt empty", func(tx *Tx) (Session, error) { return tx.SessionByAttempt("") }, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s.View(ctx, func(tx *Tx) error {
				got, err := c.get(tx)
				if c.miss {
					if !errors.Is(err, ErrNotFound) {
						t.Errorf("err %v", err)
					}
				} else if err != nil || got.ID != c.wantID {
					t.Errorf("got %+v %v", got, err)
				}
				return nil
			})
		})
	}
	s.View(ctx, func(tx *Tx) error {
		g, _ := tx.GetSession("s1")
		if g.Role != "worker" {
			t.Errorf("upsert role %q", g.Role)
		}
		return nil
	})
}

func TestTicketMutationsAndEvents(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	a := mk("T1", "r1")
	a.Deps = []task.Dep{{On: "T0", Generation: 1}}
	err := s.Tx(ctx, func(tx *Tx) error {
		if _, _, err := tx.Submit(mk("T0", "r0")); err != nil {
			return err
		}
		if _, _, err := tx.Submit(a); err != nil {
			return err
		}
		if err := tx.SetReason("T1", "why"); err != nil {
			return err
		}
		g, err := tx.BumpGeneration("T1")
		if err != nil || g != 2 {
			t.Errorf("gen %d %v", g, err)
		}
		return tx.Move("T0", task.Queued, task.Reserved, "r")
	})
	if err != nil {
		t.Fatal(err)
	}
	s.View(ctx, func(tx *Tx) error {
		tk, err := tx.Get("T1")
		if err != nil || tk.Reason != "why" || tk.Generation != 2 || len(tk.Deps) != 1 {
			t.Errorf("%+v %v", tk, err)
		}
		if _, err := tx.Get("nope"); !errors.Is(err, ErrNotFound) {
			t.Error(err)
		}
		if _, err := tx.ByReceipt("nope"); !errors.Is(err, ErrNotFound) {
			t.Error(err)
		}
		all, _ := tx.List()
		if len(all) != 2 || all[0].ID != "T0" {
			t.Errorf("list %v", all)
		}
		q, _ := tx.List(task.Queued)
		if len(q) != 1 || q[0].ID != "T1" || len(q[0].Deps) != 1 {
			t.Errorf("queued %v", q)
		}
		two, _ := tx.List(task.Queued, task.Reserved)
		if len(two) != 2 {
			t.Errorf("two %v", two)
		}
		none, _ := tx.List(task.Closed)
		if len(none) != 0 {
			t.Errorf("none %v", none)
		}
		ev, err := tx.Events("T1")
		if err != nil || len(ev) != 1 || ev[0].Kind != "submitted" {
			t.Errorf("events %v %v", ev, err)
		}
		ev, _ = tx.Events("")
		if len(ev) != 3 {
			t.Errorf("all events %v", ev)
		}
		return nil
	})
}

func TestSubmitRequiresReceiptAndReserveBadTransition(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	if err := s.Tx(ctx, func(tx *Tx) error { _, _, err := tx.Submit(mk("T1", "")); return err }); err == nil {
		t.Error("empty receipt accepted")
	}
	s.Tx(ctx, func(tx *Tx) error { _, _, err := tx.Submit(mk("T1", "r")); return err })
	err := s.Tx(ctx, func(tx *Tx) error {
		if err := tx.Move("missing", task.Queued, task.Reserved, ""); !errors.Is(err, ErrConflict) {
			t.Errorf("move missing %v", err)
		}
		if err := tx.Reserve("missing", "a", "p", "q", time.Now()); !errors.Is(err, ErrConflict) {
			t.Errorf("reserve missing %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	s.Tx(ctx, func(tx *Tx) error {
		tx.Move("T1", task.Queued, task.Reserved, "")
		return nil
	})
	ex := mk("T9", "r")
	s.Tx(ctx, func(tx *Tx) error {
		got, created, err := tx.Submit(ex)
		if err != nil || created || got.ID != "T1" {
			t.Errorf("idempotent %+v %v %v", got, created, err)
		}
		return nil
	})
}

func TestTxRollbackAndClosedStore(t *testing.T) {
	s, _ := open(t)
	ctx := context.Background()
	boom := errors.New("boom")
	err := s.Tx(ctx, func(tx *Tx) error {
		tx.Submit(mk("T1", "r1"))
		return boom
	})
	if !errors.Is(err, boom) {
		t.Fatal(err)
	}
	s.View(ctx, func(tx *Tx) error {
		if _, err := tx.Get("T1"); !errors.Is(err, ErrNotFound) {
			t.Errorf("rolled back ticket visible: %v", err)
		}
		return nil
	})
	s.Close()
	if err := s.Tx(ctx, func(*Tx) error { return nil }); err == nil {
		t.Error("tx on closed store")
	}
	if err := s.View(ctx, func(*Tx) error { return nil }); err == nil {
		t.Error("view on closed store")
	}
}
