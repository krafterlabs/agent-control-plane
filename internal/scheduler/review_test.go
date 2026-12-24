package scheduler

import (
	"errors"
	"os"
	"strings"
	"testing"

	"acp/internal/store"
	"acp/internal/task"
)

func reported(t *testing.T, e *env, b task.Brief, owner, reviews string) task.Ticket {
	t.Helper()
	tk, _, err := e.s.Submit(ctx, SubmitRequest{Brief: b, Owner: owner, Reviews: reviews})
	if err != nil {
		t.Fatal(err)
	}
	e.s.Tick(ctx)
	return get(t, e, tk.ID)
}

func TestRequiredReviewGatesAccept(t *testing.T) {
	e := newEnv(t)
	e.s.Rules.ReviewRequired = []string{"implementer"}
	work := reported(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o", "")
	if err := e.s.Report(ctx, work.ID, task.SessionID(work.ID), "done"); err != nil {
		t.Fatal(err)
	}
	accept := func() error { return e.s.Close(ctx, work.ID, "o", task.Accepted, "") }
	if err := accept(); !errors.Is(err, ErrNeedsReview) {
		t.Fatalf("accepted without a review: %v", err)
	}
	for _, verdict := range []string{"fail", "pass"} {
		rev := reported(t, e, brief("code-reviewer", task.PriorityNormal), "o", work.ID)
		if err := e.s.Report(ctx, rev.ID, task.SessionID(rev.ID), "looked"); err == nil {
			t.Fatal("a review without a verdict was recorded")
		}
		if err := e.s.Report(ctx, rev.ID, task.SessionID(rev.ID), "looked", verdict); err != nil {
			t.Fatal(err)
		}
		if err := accept(); (err == nil) != (verdict == "pass") {
			t.Fatalf("after %s: %v", verdict, err)
		}
		if verdict == "fail" {
			if err := e.s.Close(ctx, rev.ID, "o", task.Accepted, ""); err != nil {
				t.Fatalf("a review ticket needs no review of its own: %v", err)
			}
		}
	}
}

func TestReviewOfAnEarlierAttemptDoesNotCount(t *testing.T) {
	e := newEnv(t)
	e.s.Rules.ReviewRequired = []string{"implementer"}
	work := reported(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o", "")
	e.s.Report(ctx, work.ID, task.SessionID(work.ID), "done")
	rev := reported(t, e, brief("code-reviewer", task.PriorityNormal), "o", work.ID)
	e.s.Report(ctx, rev.ID, task.SessionID(rev.ID), "ok", "pass")
	if err := e.s.Close(ctx, work.ID, "o", task.FailedD, "redo"); err != nil {
		t.Fatal(err)
	}
	if err := e.s.Rework(ctx, work.ID, "o"); err != nil {
		t.Fatal(err)
	}
	e.s.Tick(ctx)
	if err := e.s.Report(ctx, work.ID, task.SessionID(work.ID), "done again"); err != nil {
		t.Fatal(err)
	}
	if err := e.s.Close(ctx, work.ID, "o", task.Accepted, ""); !errors.Is(err, ErrNeedsReview) {
		t.Fatalf("an old review let new work through: %v", err)
	}
}

func TestReviewNeedsReportedWork(t *testing.T) {
	e := newEnv(t)
	work := reported(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o", "")
	if _, _, err := e.s.Submit(ctx, SubmitRequest{Brief: brief("code-reviewer", task.PriorityNormal), Owner: "o", Reviews: work.ID}); err == nil {
		t.Fatal("running work cannot be reviewed")
	}
	if err := e.s.Report(ctx, work.ID, task.SessionID(work.ID), "done", "pass"); err == nil {
		t.Fatal("a verdict on an ordinary ticket was recorded")
	}
}

func TestReworkTellsTheWorkerWhy(t *testing.T) {
	e := newEnv(t)
	e.s.BriefDir = t.TempDir()
	work := reported(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o", "")
	e.s.Report(ctx, work.ID, task.SessionID(work.ID), "done")
	if err := e.s.Close(ctx, work.ID, "o", task.FailedD, "the flag is not tested"); err != nil {
		t.Fatal(err)
	}
	if err := e.s.Rework(ctx, work.ID, "o"); err != nil {
		t.Fatal(err)
	}
	e.s.Tick(ctx)
	got, err := os.ReadFile(task.BriefFile(e.s.BriefDir, work.ID))
	if err != nil || !strings.Contains(string(got), "sent back: the flag is not tested") {
		t.Fatalf("%q %v", got, err)
	}
}

func TestReworkAfterAcceptDropsTheOldReason(t *testing.T) {
	e := newEnv(t)
	e.s.BriefDir = t.TempDir()
	work := reported(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o", "")
	run := func(d task.Disposition, reason string) {
		t.Helper()
		if d == task.Accepted {
			if err := e.s.Report(ctx, work.ID, task.SessionID(work.ID), "done"); err != nil {
				t.Fatal(err)
			}
		}
		if err := e.s.Close(ctx, work.ID, "o", d, reason); err != nil {
			t.Fatal(err)
		}
		if err := e.s.Rework(ctx, work.ID, "o"); err != nil {
			t.Fatal(err)
		}
		e.s.Tick(ctx)
	}
	run(task.FailedD, "no test")
	run(task.Accepted, "")
	got, err := os.ReadFile(task.BriefFile(e.s.BriefDir, work.ID))
	if err != nil || strings.Contains(string(got), "sent back") {
		t.Fatalf("%q %v", got, err)
	}
}

func TestALateReviewOfAnOldAttemptDoesNotHideThePass(t *testing.T) {
	e := newEnv(t)
	work := reported(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o", "")
	if err := e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		if err := tx.Event(work.ID, "review", "pass "+work.Attempt+" r1"); err != nil {
			return err
		}
		return tx.Event(work.ID, "review", "fail att-old r0")
	}); err != nil {
		t.Fatal(err)
	}
	var got string
	e.s.Store.View(ctx, func(tx *store.Tx) (err error) { got, err = Verdict(tx, work); return })
	if got != "pass" {
		t.Fatalf("verdict %q", got)
	}
}
