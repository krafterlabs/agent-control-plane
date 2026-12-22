package scheduler

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
)

func TestMessageWaitsForIdleThenDeliversOnce(t *testing.T) {
	e := newEnv(t)
	tk := running(t, e, "owner1")
	if _, err := e.s.Message(ctx, tk.ID, "owner1", "use the v2 API"); err != nil {
		t.Fatal(err)
	}
	if n, err := e.s.Deliver(ctx); err != nil || n != 0 {
		t.Fatalf("delivered without an idle reading: %d %v", n, err)
	}
	setActivity(t, e, tk, constants.ACTIVITY_WORKING)
	if n, _ := e.s.Deliver(ctx); n != 0 {
		t.Fatal("delivered into a working turn")
	}
	setActivity(t, e, tk, constants.ACTIVITY_IDLE)
	if n, err := e.s.Deliver(ctx); err != nil || n != 1 {
		t.Fatalf("idle worker did not get the message: %d %v", n, err)
	}
	if n, _ := e.s.Deliver(ctx); n != 0 {
		t.Fatal("message delivered twice")
	}
	if out := pane(t, e, tk); out != constants.MESSAGE_PREFIX+"use the v2 API" {
		t.Fatalf("pane got %q", out)
	}
	ms := messages(t, e, tk.ID)
	if len(ms) != 1 || ms[0].State != constants.MESSAGE_DELIVERED {
		t.Fatalf("%+v", ms)
	}
	var rows map[string]store.ActivityRow
	e.s.Store.View(ctx, func(tx *store.Tx) (err error) { rows, err = tx.Activities(); return })
	if r := rows[tk.ID]; r.State != constants.ACTIVITY_WORKING || r.Event != constants.MESSAGE_EVENT {
		t.Fatalf("delivery must mark the worker busy: %+v", r)
	}
}

func TestOneMessagePerIdleTurn(t *testing.T) {
	e := newEnv(t)
	tk := running(t, e, "o")
	e.s.Message(ctx, tk.ID, "o", "first")
	e.s.Message(ctx, tk.ID, "o", "second")
	setActivity(t, e, tk, constants.ACTIVITY_IDLE)
	if n, _ := e.s.Deliver(ctx); n != 1 {
		t.Fatalf("delivered %d in one idle turn", n)
	}
	if out := pane(t, e, tk); !strings.HasSuffix(out, "first") {
		t.Fatalf("oldest first: %q", out)
	}
	setActivity(t, e, tk, constants.ACTIVITY_IDLE)
	if n, _ := e.s.Deliver(ctx); n != 1 || !strings.HasSuffix(pane(t, e, tk), "second") {
		t.Fatal("second message not delivered on the next idle turn")
	}
}

func TestMessageRefusals(t *testing.T) {
	e := newEnv(t)
	tk := running(t, e, "owner1")
	if _, err := e.s.Message(ctx, tk.ID, "intruder", "x"); !errors.Is(err, ErrNotOwner) {
		t.Fatalf("non-owner sent: %v", err)
	}
	if _, err := e.s.Message(ctx, tk.ID, "owner1", "two\nlines"); err == nil {
		t.Fatal("multi-line message accepted")
	}
	q := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "owner1")
	if _, err := e.s.Message(ctx, q.ID, "owner1", "x"); err == nil || !strings.Contains(err.Error(), "queued") {
		t.Fatalf("message to a queued ticket: %v", err)
	}
}

func TestPendingMessageFailsWhenTheTicketEndsOrRelaunches(t *testing.T) {
	e := newEnv(t)
	tk := running(t, e, "o")
	e.s.Message(ctx, tk.ID, "o", "late")
	if err := e.s.Close(ctx, tk.ID, "o", task.DroppedD, "done"); err != nil {
		t.Fatal(err)
	}
	if n, err := e.s.Deliver(ctx); err != nil || n != 0 {
		t.Fatalf("%d %v", n, err)
	}
	if ms := messages(t, e, tk.ID); ms[0].State != constants.MESSAGE_FAILED || !strings.Contains(ms[0].Reason, "dropped") {
		t.Fatalf("%+v", ms)
	}
}

func TestUncertainSendIsFailedNeverRetried(t *testing.T) {
	e := newEnv(t)
	tk := running(t, e, "o")
	e.s.Message(ctx, tk.ID, "o", "maybe")
	setActivity(t, e, tk, constants.ACTIVITY_IDLE)
	e.s.Host = sendErrHost{Host: e.host, err: terminal.ErrUncertain}
	if n, err := e.s.Deliver(ctx); err != nil || n != 0 {
		t.Fatalf("%d %v", n, err)
	}
	ms := messages(t, e, tk.ID)
	if ms[0].State != constants.MESSAGE_FAILED || !strings.Contains(ms[0].Reason, "may have reached") {
		t.Fatalf("%+v", ms)
	}
	setActivity(t, e, tk, constants.ACTIVITY_IDLE)
	e.s.Host = e.host
	if n, _ := e.s.Deliver(ctx); n != 0 || pane(t, e, tk) != "" {
		t.Fatal("an uncertain send was retried")
	}
}

func TestFailedSendLeavesTheWorkerIdleForTheNextMessage(t *testing.T) {
	e := newEnv(t)
	tk := running(t, e, "o")
	e.s.Message(ctx, tk.ID, "o", "lost")
	e.s.Message(ctx, tk.ID, "o", "next")
	setActivity(t, e, tk, constants.ACTIVITY_IDLE)
	e.s.Host = sendErrHost{Host: e.host, err: errors.New("load-buffer failed")}
	if n, err := e.s.Deliver(ctx); err != nil || n != 0 {
		t.Fatalf("%d %v", n, err)
	}
	var rows map[string]store.ActivityRow
	e.s.Store.View(ctx, func(tx *store.Tx) (err error) { rows, err = tx.Activities(); return })
	if r := rows[tk.ID]; r.State != constants.ACTIVITY_IDLE {
		t.Fatalf("a send that never reached the pane left the worker marked busy: %+v", r)
	}
	e.s.Host = e.host
	if n, err := e.s.Deliver(ctx); err != nil || n != 1 || !strings.HasSuffix(pane(t, e, tk), "next") {
		t.Fatalf("the next message never went out: %d %v", n, err)
	}
}

type sendErrHost struct {
	terminal.Host
	err error
}

func (h sendErrHost) Send(context.Context, terminal.Handle, string) error { return h.err }

func running(t *testing.T, e *env, owner string) task.Ticket {
	t.Helper()
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "m/**"), owner)
	e.s.Tick(ctx)
	tk = get(t, e, tk.ID)
	if tk.State != task.Running {
		t.Fatalf("not running: %s", tk.State)
	}
	return tk
}

func setActivity(t *testing.T, e *env, tk task.Ticket, state string) {
	t.Helper()
	*e.clk = e.clk.Add(time.Second)
	if err := e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		return tx.PutActivity(store.ActivityRow{Ticket: tk.ID, Attempt: tk.Attempt, State: state, Event: "test", TS: *e.clk})
	}); err != nil {
		t.Fatal(err)
	}
}

func pane(t *testing.T, e *env, tk task.Ticket) string {
	t.Helper()
	var s store.Session
	e.s.Store.View(ctx, func(tx *store.Tx) (err error) { s, err = tx.GetSession(task.SessionID(tk.ID)); return })
	out, err := e.host.Read(ctx, terminal.Handle{Locator: s.Locator, Birth: s.Birth, AttemptID: s.Attempt}, 0)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func messages(t *testing.T, e *env, id string) []store.MessageRow {
	t.Helper()
	var ms []store.MessageRow
	if err := e.s.Store.View(ctx, func(tx *store.Tx) (err error) { ms, err = tx.Messages(id); return }); err != nil {
		t.Fatal(err)
	}
	return ms
}

func TestMissingTerminalRecordFailsTheMessageNotThePass(t *testing.T) {
	e := newEnv(t)
	a := running(t, e, "o")
	b := submit(t, e, brief("implementer", task.PriorityNormal, "n/**"), "o")
	e.s.Tick(ctx)
	b = get(t, e, b.ID)
	e.s.Message(ctx, a.ID, "o", "to a")
	e.s.Message(ctx, b.ID, "o", "to b")
	setActivity(t, e, a, constants.ACTIVITY_IDLE)
	setActivity(t, e, b, constants.ACTIVITY_IDLE)
	db, err := sql.Open("sqlite", e.path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(`DELETE FROM sessions WHERE id=?`, task.SessionID(a.ID)); err != nil {
		t.Fatal(err)
	}
	db.Close()
	if n, err := e.s.Deliver(ctx); err != nil || n != 1 {
		t.Fatalf("one bad ticket stopped the pass: %d %v", n, err)
	}
	if ms := messages(t, e, a.ID); ms[0].State != constants.MESSAGE_FAILED || !strings.Contains(ms[0].Reason, "terminal") {
		t.Fatalf("%+v", ms)
	}
}

func TestMessageStuckInSendingIsFailedNotResent(t *testing.T) {
	e := newEnv(t)
	tk := running(t, e, "o")
	id, err := e.s.Message(ctx, tk.ID, "o", "hello")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.s.Store.Tx(ctx, func(tx *store.Tx) error { return tx.ClaimMessage(id, e.s.now()) }); err != nil {
		t.Fatal(err)
	}
	e.s.Deliver(ctx)
	if ms := messages(t, e, tk.ID); ms[0].State != constants.MESSAGE_SENDING {
		t.Fatalf("a send in progress was touched: %+v", ms[0])
	}
	*e.clk = e.clk.Add(time.Hour)
	if _, err := e.s.Deliver(ctx); err != nil {
		t.Fatal(err)
	}
	if ms := messages(t, e, tk.ID); ms[0].State != constants.MESSAGE_FAILED {
		t.Fatalf("still stuck: %+v", ms[0])
	}
	if out := pane(t, e, tk); out != "" {
		t.Fatalf("resent: %q", out)
	}
}
