package scheduler

import (
	"strings"
	"testing"
	"time"

	"acp/internal/store"
	"acp/internal/task"
)

func TestScheduleSubmitsWhenDueAndNeverOverlaps(t *testing.T) {
	e := newEnv(t)
	put := func() {
		if err := e.s.Store.Tx(ctx, func(tx *store.Tx) error {
			return tx.PutSchedule(store.Schedule{Name: "nightly", Owner: "o", Every: time.Hour, Next: e.s.Now().Add(time.Hour), Brief: brief("implementer", task.PriorityNormal, "a/**")})
		}); err != nil {
			t.Fatal(err)
		}
	}
	due := func() []task.Ticket {
		got, err := e.s.SubmitDue(ctx)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	put()
	if got := due(); len(got) != 0 {
		t.Fatalf("early: %v", got)
	}
	*e.clk = e.clk.Add(time.Hour)
	first := due()
	if len(first) != 1 || first[0].Owner != "o" || first[0].Brief.Text != "do it" {
		t.Fatalf("%+v", first)
	}
	if got := due(); len(got) != 0 {
		t.Fatalf("twice in one period: %v", got)
	}
	*e.clk = e.clk.Add(time.Hour)
	if got := due(); len(got) != 0 {
		t.Fatalf("previous run still open: %v", got)
	}
	if err := e.s.Close(ctx, first[0].ID, "o", task.DroppedD, "done with it"); err != nil {
		t.Fatal(err)
	}
	*e.clk = e.clk.Add(time.Hour)
	if got := due(); len(got) != 1 || got[0].ID == first[0].ID {
		t.Fatalf("next period: %v", got)
	}
}

func TestScheduleThatCannotBeSubmittedWaitsForItsNextPeriod(t *testing.T) {
	e := newEnv(t)
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		return tx.PutSchedule(store.Schedule{Name: "gone", Owner: "o", Every: time.Hour, Next: e.s.Now(), Brief: brief("nobody", task.PriorityNormal)})
	})
	if _, err := e.s.SubmitDue(ctx); err == nil {
		t.Fatal("unknown role must be reported")
	}
	if _, err := e.s.SubmitDue(ctx); err != nil {
		t.Fatalf("retried at once: %v", err)
	}
}

func TestScheduleFailureIsKeptAndTimesDoNotDrift(t *testing.T) {
	e := newEnv(t)
	planned := e.s.Now()
	get := func() store.Schedule {
		var all []store.Schedule
		e.s.Store.View(ctx, func(tx *store.Tx) (err error) { all, err = tx.Schedules(); return })
		return all[0]
	}
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		return tx.PutSchedule(store.Schedule{Name: "gone", Owner: "o", Every: time.Hour, Next: planned, Brief: brief("nobody", task.PriorityNormal)})
	})
	*e.clk = e.clk.Add(3*time.Hour + time.Minute)
	e.s.SubmitDue(ctx)
	got := get()
	if !strings.Contains(got.Error, "nobody") || !got.Next.Equal(planned.Add(4*time.Hour)) {
		t.Fatalf("%q next %s", got.Error, got.Next.Sub(planned))
	}
	got.Brief.Role, got.Brief.Name = "implementer", "n"
	e.s.Store.Tx(ctx, func(tx *store.Tx) error { return tx.PutSchedule(got) })
	*e.clk = e.clk.Add(time.Hour)
	if _, err := e.s.SubmitDue(ctx); err != nil || get().Error != "" {
		t.Fatalf("%v %q", err, get().Error)
	}
}
