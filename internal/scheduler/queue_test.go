package scheduler

import (
	"testing"

	"acp/internal/task"
)

func TestAHeldTicketStaysQueuedUntilReleased(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	if err := e.s.Hold(ctx, tk.ID, "someone-else", false, true); err == nil {
		t.Fatal("another owner held the ticket")
	}
	if err := e.s.Hold(ctx, tk.ID, "o", false, true); err != nil {
		t.Fatal(err)
	}
	if got, err := e.s.Tick(ctx); err != nil || len(got) != 0 {
		t.Fatalf("held ticket launched: %v %v", got, err)
	}
	if h := get(t, e, tk.ID); !h.Held || h.Reason != "held by owner" {
		t.Fatalf("held=%v reason=%q", h.Held, h.Reason)
	}
	if err := e.s.Hold(ctx, tk.ID, "", true, false); err != nil {
		t.Fatal(err)
	}
	if got, err := e.s.Tick(ctx); err != nil || len(got) != 1 {
		t.Fatalf("released ticket did not launch: %v %v", got, err)
	}
	if err := e.s.Hold(ctx, tk.ID, "o", false, true); err == nil {
		t.Fatal("a running ticket was held")
	}
}

func TestAPausedQueueLaunchesNothingAndTouchesNoRunningWork(t *testing.T) {
	e := newEnv(t)
	running := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	if err := e.s.PauseQueue(ctx, true); err != nil {
		t.Fatal(err)
	}
	waiting := submit(t, e, brief("implementer", task.PriorityNormal, "b/**"), "o")
	if got, err := e.s.Tick(ctx); err != nil || len(got) != 0 {
		t.Fatalf("launched while paused: %v %v", got, err)
	}
	if w := get(t, e, waiting.ID); w.Reason != "queue paused" {
		t.Fatalf("reason %q", w.Reason)
	}
	if r := get(t, e, running.ID); r.State != task.Running {
		t.Fatalf("running ticket is %s", r.State)
	}
	if err := e.s.PauseQueue(ctx, false); err != nil {
		t.Fatal(err)
	}
	if got, err := e.s.Tick(ctx); err != nil || len(got) != 1 {
		t.Fatalf("resume did not launch: %v %v", got, err)
	}
}

func TestPriorityMovesATicketUp(t *testing.T) {
	e := newEnv(t)
	if err := e.s.PauseQueue(ctx, true); err != nil {
		t.Fatal(err)
	}
	first := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	second := submit(t, e, brief("implementer", task.PriorityNormal, "b/**"), "o")
	if err := e.s.Prioritize(ctx, second.ID, "o", false, task.PriorityHigh); err != nil {
		t.Fatal(err)
	}
	if err := e.s.PauseQueue(ctx, false); err != nil {
		t.Fatal(err)
	}
	got, err := e.s.Tick(ctx)
	if err != nil || len(got) != 2 || got[0].ID != second.ID || got[1].ID != first.ID {
		t.Fatalf("%v %v", got, err)
	}
}
