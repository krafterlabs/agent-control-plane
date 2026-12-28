package scheduler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"acp/internal/terminal/terminalmock"

	"go.uber.org/mock/gomock"

	"acp/internal/config"
	"acp/internal/provider"
	"acp/internal/store"
	"acp/internal/task"
	"acp/internal/terminal"
	"acp/internal/terminal/fake"
)

func TestOrderingPriorityArrivalAndScanPastBlocked(t *testing.T) {
	e := newEnv(t)
	lock := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	blocked := submit(t, e, brief("implementer", task.PriorityHigh, "a/x.go"), "o")
	free := submit(t, e, brief("implementer", task.PriorityLow, "b/**"), "o")
	got, err := e.s.Tick(ctx)
	if err != nil || len(got) != 1 || got[0].ID != free.ID {
		t.Fatalf("expected only %s launched, got %v %v", free.ID, got, err)
	}
	if b := get(t, e, blocked.ID); b.State != task.Queued || !strings.Contains(b.Reason, lock.ID) {
		t.Errorf("blocked: %s %q", b.State, b.Reason)
	}
}

func TestQueuedHoldsNoLease(t *testing.T) {
	e := newEnv(t)
	submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	x := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	if get(t, e, x.ID).State != task.Queued {
		t.Fatal("overlap admitted")
	}

	y := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	_ = y
	z := submit(t, e, brief("implementer", task.PriorityNormal, "z/**"), "o")
	e.s.Tick(ctx)
	if get(t, e, z.ID).State != task.Running {
		t.Fatal("queued work blocked a disjoint request")
	}
}

func TestPriorityInheritanceThroughDeps(t *testing.T) {
	e := newEnv(t)

	submit(t, e, brief("implementer", task.PriorityNormal, "r1/**"), "o")
	submit(t, e, brief("implementer", task.PriorityNormal, "r2/**"), "o")
	e.s.Tick(ctx)
	low := submit(t, e, brief("implementer", task.PriorityLow, "l/**"), "o")
	mid := submit(t, e, brief("implementer", task.PriorityNormal, "m/**"), "o")
	hb := brief("implementer", task.PriorityHigh, "h/**")
	hb.After = []string{low.ID}
	submit(t, e, hb, "o")
	got, _ := e.s.Tick(ctx)
	if len(got) != 1 || got[0].ID != low.ID {
		t.Fatalf("low prerequisite should inherit high priority and win the last slot over %s: %v", mid.ID, got)
	}
}

func TestCapacityCapAcrossConcurrentSchedulers(t *testing.T) {
	e := newEnv(t)
	for i := 0; i < 12; i++ {
		submit(t, e, brief("implementer", task.PriorityNormal, fmt.Sprintf("p%d/**", i)), "o")
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		st, err := store.Open(ctx, e.path)
		if err != nil {
			t.Fatal(err)
		}
		defer st.Close()
		sc := *e.s
		sc.Store = st
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 5; j++ {
				if _, err := sc.Tick(ctx); err != nil {
					t.Error(err)
				}
			}
		}()
	}
	wg.Wait()
	if e.host.Launches != 3 {
		t.Fatalf("claude cap is 3, launched %d", e.host.Launches)
	}
	var running int
	e.s.Store.View(ctx, func(tx *store.Tx) error {
		ts, _ := tx.List(task.Running)
		running = len(ts)
		return nil
	})
	if running != 3 {
		t.Fatalf("running %d", running)
	}
}

func TestConcurrentLeasesNeverOverlap(t *testing.T) {
	e := newEnv(t)
	e.s.Rules.Providers["claude"] = config.Provider{Adapter: "claude", MaxSessions: 50}
	for i := 0; i < 10; i++ {
		submit(t, e, brief("implementer", task.PriorityNormal, "shared/**"), "o")
	}
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		st, _ := store.Open(ctx, e.path)
		defer st.Close()
		sc := *e.s
		sc.Store = st
		wg.Add(1)
		go func() { defer wg.Done(); sc.Tick(ctx) }()
	}
	wg.Wait()
	if e.host.Launches != 1 {
		t.Fatalf("overlapping scope launched %d times", e.host.Launches)
	}
}

func TestRetryReusesReceiptOneSpawn(t *testing.T) {
	e := newEnv(t)
	req := SubmitRequest{Brief: brief("implementer", task.PriorityNormal, "a/**"), Owner: "o", Receipt: "rcpt-fixed"}
	a, created, _ := e.s.Submit(ctx, req)
	b, created2, _ := e.s.Submit(ctx, req)
	if a.ID != b.ID || !created || created2 {
		t.Fatalf("retry created a second ticket: %v %v", a.ID, b.ID)
	}
	e.s.Tick(ctx)
	e.s.Tick(ctx)
	e.s.Submit(ctx, req)
	e.s.Tick(ctx)
	if e.host.Launches != 1 {
		t.Fatalf("spawned %d times", e.host.Launches)
	}
}

func TestPreviewWritesNothing(t *testing.T) {
	e := newEnv(t)
	ex, err := e.s.Preview(ctx, brief("implementer", task.PriorityNormal, "a/**"))
	if err != nil || ex.Chosen == "" {
		t.Fatal(ex, err)
	}
	e.s.Store.View(ctx, func(tx *store.Tx) error {
		ts, _ := tx.List()
		ev, _ := tx.Events("")
		if len(ts) != 0 || len(ev) != 0 {
			t.Errorf("preview wrote: %d tickets %d events", len(ts), len(ev))
		}
		return nil
	})
	if e.host.Launches != 0 {
		t.Error("preview spawned")
	}
}

func TestUncertainLaunchAdoptedByAttemptID(t *testing.T) {
	e := newEnv(t)
	e.host.UncertainAfterLaunch = true
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	if got := get(t, e, tk.ID); got.State != task.Uncertain {
		t.Fatalf("state %s", got.State)
	}

	other := submit(t, e, brief("implementer", task.PriorityNormal, "a/x"), "o")
	e.host.UncertainAfterLaunch = false
	e.s.Tick(ctx)
	if get(t, e, other.ID).State != task.Queued {
		t.Fatal("uncertain reservation released too early")
	}
	if err := e.s.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, tk.ID); got.State != task.Running {
		t.Fatalf("not adopted: %s", got.State)
	}
	if e.host.Launches != 1 {
		t.Fatalf("launches %d (adoption must not respawn)", e.host.Launches)
	}
}

func TestUncertainAbsentReleasedOnlyAfterGrace(t *testing.T) {
	e := newEnv(t)
	e.host.LaunchErr = func(terminal.LaunchSpec) error { return terminal.ErrUncertain }
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	e.s.Reconcile(ctx)
	if get(t, e, tk.ID).State != task.Uncertain {
		t.Fatal("released inside grace")
	}
	*e.clk = e.clk.Add(time.Minute)
	e.s.Reconcile(ctx)
	if got := get(t, e, tk.ID); got.State != task.Queued {
		t.Fatalf("not requeued after proven absence: %s", got.State)
	}
}

func TestDefiniteLaunchFailure(t *testing.T) {
	e := newEnv(t)
	e.host.LaunchErr = func(terminal.LaunchSpec) error { return errors.New("no such binary") }
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	if got := get(t, e, tk.ID); got.State != task.Failed || !strings.Contains(got.Reason, "no such binary") {
		t.Fatalf("%s %q", got.State, got.Reason)
	}
}

func TestDependencyLifecycle(t *testing.T) {
	e := newEnv(t)
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	bb := brief("implementer", task.PriorityNormal, "b/**")
	bb.After = []string{a.ID}
	b := submit(t, e, bb, "o")
	e.s.Tick(ctx)
	if get(t, e, b.ID).State != task.Queued || get(t, e, a.ID).State != task.Running {
		t.Fatal("dependent launched early")
	}
	if err := e.s.Report(ctx, a.ID, task.SessionID(a.ID), "done"); err != nil {
		t.Fatal(err)
	}
	e.s.Tick(ctx)
	if get(t, e, b.ID).State != task.Queued {
		t.Fatal("released before acceptance")
	}
	if err := e.s.Close(ctx, a.ID, "o", task.Accepted, ""); err != nil {
		t.Fatal(err)
	}
	e.s.Tick(ctx)
	if get(t, e, b.ID).State != task.Running {
		t.Fatalf("join not released: %s", get(t, e, b.ID).State)
	}
}

func TestFailedPrerequisiteStalesConsumerAndCycleRejected(t *testing.T) {
	e := newEnv(t)
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	bb := brief("implementer", task.PriorityNormal, "b/**")
	bb.After = []string{a.ID}
	b := submit(t, e, bb, "o")
	e.s.Tick(ctx)
	if err := e.s.Close(ctx, a.ID, "o", task.FailedD, "broke"); err != nil {
		t.Fatal(err)
	}
	e.s.Tick(ctx)
	if got := get(t, e, b.ID); got.State != task.Stale {
		t.Fatalf("consumer %s", got.State)
	}
	cb := brief("implementer", task.PriorityNormal, "c/**")
	cb.After = []string{"T-missing"}
	if _, _, err := e.s.Submit(ctx, SubmitRequest{Brief: cb}); err == nil {
		t.Error("unknown prerequisite accepted")
	}
}

func TestCloseOwnerAndKill(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "owner1")
	e.s.Tick(ctx)
	if err := e.s.Close(ctx, tk.ID, "intruder", task.DroppedD, "x"); !errors.Is(err, ErrNotOwner) {
		t.Fatalf("non-owner closed: %v", err)
	}
	if err := e.s.Close(ctx, tk.ID, "owner1", task.DroppedD, ""); err == nil {
		t.Fatal("dropped without reason accepted")
	}
	if err := e.s.Close(ctx, tk.ID, "owner1", task.Accepted, ""); err == nil {
		t.Fatal("accept before report")
	}
	if err := e.s.Close(ctx, tk.ID, "owner1", task.DroppedD, "not needed"); err != nil {
		t.Fatal(err)
	}
	obs, _ := e.host.Inventory(ctx)
	for _, o := range obs {
		if o.Alive {
			t.Error("pane survived close")
		}
	}

	n := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	if get(t, e, n.ID).State != task.Running {
		t.Error("lease not released")
	}
}

func TestCloseDoesNotKillReusedPane(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	sess := task.SessionID(tk.ID)
	var loc string
	e.s.Store.View(ctx, func(tx *store.Tx) error { s, _ := tx.GetSession(sess); loc = s.Locator; return nil })
	e.host.Die(loc)
	e.host.Replace(loc)
	if err := e.s.Close(ctx, tk.ID, "o", task.DroppedD, "gone"); err != nil {
		t.Fatal(err)
	}
	obs, _ := e.host.Inventory(ctx)
	alive := 0
	for _, o := range obs {
		if o.Alive {
			alive++
		}
	}
	if alive != 1 {
		t.Fatal("close killed an unrelated process at a reused address")
	}
}

func TestReworkInvalidatesDependents(t *testing.T) {
	e := newEnv(t)
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	e.s.Report(ctx, a.ID, task.SessionID(a.ID), "ok")
	e.s.Close(ctx, a.ID, "o", task.Accepted, "")
	bb := brief("implementer", task.PriorityNormal, "b/**")
	bb.After = []string{a.ID}
	b := submit(t, e, bb, "o")
	e.s.Tick(ctx)
	if get(t, e, b.ID).State != task.Running {
		t.Fatal("setup")
	}
	if err := e.s.Rework(ctx, a.ID, "o"); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, a.ID); got.State != task.Queued || got.Generation != 2 {
		t.Fatalf("a: %s gen %d", got.State, got.Generation)
	}
	if got := get(t, e, b.ID); got.State != task.Blocked {
		t.Fatalf("running dependent %s", got.State)
	}
}

func TestReportRequiresOwnSession(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	if err := e.s.Report(ctx, tk.ID, "run-other", "x"); !errors.Is(err, ErrNotOwner) {
		t.Fatal(err)
	}
}

type earlyHost struct {
	*fake.Host
	during func(terminal.LaunchSpec)
	err    error
}

func (h earlyHost) Launch(c context.Context, spec terminal.LaunchSpec) (terminal.Handle, error) {
	handle, err := h.Host.Launch(c, spec)
	h.during(spec)
	if h.err != nil {
		return terminal.Handle{}, h.err
	}
	return handle, err
}

func TestReportBeforeTheLaunchIsRecorded(t *testing.T) {
	for name, launchErr := range map[string]error{"reserved": nil, "uncertain": terminal.ErrUncertain} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
			who := task.SessionID(tk.ID)
			report := func() error { return e.s.Report(ctx, tk.ID, who, "done") }
			enroll := func(attempt string) {
				if err := e.s.Store.Tx(ctx, func(tx *store.Tx) error {
					return tx.PutSession(store.Session{ID: who, Role: "worker", Birth: "1:" + attempt, Attempt: attempt})
				}); err != nil {
					t.Fatal(err)
				}
			}
			var early error
			e.s.Host = earlyHost{Host: e.host, err: launchErr, during: func(spec terminal.LaunchSpec) {
				enroll("earlier-attempt")
				if err := report(); !errors.Is(err, ErrNotOwner) {
					t.Errorf("a session of another attempt reported: %v", err)
				}
				enroll(spec.AttemptID)
				if launchErr == nil {
					early = report()
				}
			}}
			e.s.Tick(ctx)
			if launchErr != nil {
				early = report()
			}
			if early != nil {
				t.Fatal(early)
			}
			if got := get(t, e, tk.ID); got.State != task.Reported {
				t.Fatalf("%s %q", got.State, got.Reason)
			}
		})
	}
}

func TestNoEligibleCandidateStaysQueuedWithReason(t *testing.T) {
	e := newEnv(t)
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		return tx.PutQuota("claude", "seven_day", 99, e.clk.Add(-time.Minute), e.clk.Add(time.Hour))
	})
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	got, _ := e.s.Tick(ctx)
	if len(got) != 0 {
		t.Fatal("launched over quota")
	}
	if r := get(t, e, tk.ID); r.State != task.Queued || !strings.Contains(r.Reason, "quota 99%") {
		t.Fatalf("%s %q", r.State, r.Reason)
	}
}

func TestLostRunningTerminalIsNeverRelaunched(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	var loc string
	e.s.Store.View(ctx, func(tx *store.Tx) error { s, _ := tx.GetSession(task.SessionID(tk.ID)); loc = s.Locator; return nil })
	e.host.Die(loc)
	*e.clk = e.clk.Add(10 * time.Minute)
	for i := 0; i < 2; i++ {
		if err := e.s.Reconcile(ctx); err != nil {
			t.Fatal(err)
		}
	}
	e.s.Tick(ctx)
	got := get(t, e, tk.ID)
	if e.host.Launches != 1 || got.State != task.Blocked || !strings.Contains(got.Reason, "terminal lost") {
		t.Fatalf("launches=%d state=%s reason=%q", e.host.Launches, got.State, got.Reason)
	}

	n := submit(t, e, brief("implementer", task.PriorityNormal, "a/x"), "o")
	e.s.Tick(ctx)
	if get(t, e, n.ID).State != task.Queued {
		t.Fatal("lost ticket released its scope")
	}
	if err := e.s.Close(ctx, tk.ID, "o", task.FailedD, "agent crashed"); err != nil {
		t.Fatal(err)
	}
	e.s.Tick(ctx)
	if get(t, e, n.ID).State != task.Running {
		t.Fatal("scope not released after explicit close")
	}
}

func TestOperatorCloseGuards(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "owner")
	e.s.Tick(ctx)
	cur := get(t, e, tk.ID)
	if err := e.s.OperatorClose(ctx, tk.ID, cur.Attempt, task.Accepted, "x"); err == nil {
		t.Fatal("operator accepted work")
	}
	if err := e.s.OperatorClose(ctx, tk.ID, cur.Attempt, task.DroppedD, ""); err == nil {
		t.Fatal("no reason accepted")
	}
	if err := e.s.OperatorClose(ctx, tk.ID, "att-stale", task.DroppedD, "x"); !errors.Is(err, ErrChanged) {
		t.Fatalf("stale attempt: %v", err)
	}
	if get(t, e, tk.ID).State != task.Running {
		t.Fatal("guarded call mutated the ticket")
	}
	if err := e.s.OperatorClose(ctx, tk.ID, cur.Attempt, task.DroppedD, "operator decision"); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, tk.ID); got.State != task.Dropped {
		t.Fatal(got.State)
	}
	obs, _ := e.host.Inventory(ctx)
	for _, o := range obs {
		if o.Alive {
			t.Error("terminal survived")
		}
	}
}

func TestRulesetNeverReservesAnUnlaunchableProfile(t *testing.T) {
	e := newEnv(t)
	e.s.Rules.Profiles["review"] = config.Profile{Provider: "codex", ModelRef: "operator_review_model", Effort: "medium", Access: "read_only"}
	e.s.Rules.Providers["codex"] = config.Provider{Adapter: "codex", MaxSessions: 1}
	e.s.Launchable = provider.Launchable(e.s.Rules, func(string) (string, error) { return "", errors.New("absent") })
	e.s.Argv = provider.Argv(e.s.Rules, "/b", "")
	b := brief("code-reviewer", task.PriorityNormal)
	ex, err := e.s.Preview(ctx, b)
	if err != nil || ex.Chosen != "" || !strings.Contains(ex.String(), "operator_review_model") {
		t.Fatalf("preview must not call the unlaunchable profile eligible:\n%s %v", ex.String(), err)
	}
	tk := submit(t, e, b, "o")
	e.s.Tick(ctx)
	got := get(t, e, tk.ID)
	if got.State != task.Queued || !strings.Contains(got.Reason, "cannot launch") || e.host.Launches != 0 {
		t.Fatalf("state=%s reason=%q launches=%d", got.State, got.Reason, e.host.Launches)
	}
}

func TestRecordedQuotaIsEnforced(t *testing.T) {
	e := newEnv(t)
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		return tx.PutQuota("claude", "seven_day", 95, e.clk.Add(-time.Minute), e.clk.Add(time.Hour))
	})
	b := brief("implementer", task.PriorityNormal, "a/**")
	ex, _ := e.s.Preview(ctx, b)
	if ex.Chosen != "" || !strings.Contains(ex.String(), "quota 95%") {
		t.Fatalf("preview ignored recorded quota:\n%s", ex)
	}
	tk := submit(t, e, b, "o")
	e.s.Tick(ctx)
	if got := get(t, e, tk.ID); got.State != task.Queued || !strings.Contains(got.Reason, "quota 95%") || e.host.Launches != 0 {
		t.Fatalf("%s %q launches=%d", got.State, got.Reason, e.host.Launches)
	}
	*e.clk = e.clk.Add(2 * time.Hour)
	e.s.Tick(ctx)
	if get(t, e, tk.ID).State != task.Running {
		t.Fatal("expired quota still blocking")
	}
}

func TestRecordedSonnetWeekSkipsOnlySonnetProfiles(t *testing.T) {
	e := newEnv(t)
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		return tx.PutQuota("claude", "seven_day_sonnet", 99, e.clk.Add(-time.Minute), e.clk.Add(time.Hour))
	})
	sonnet := 0
	for _, role := range []string{"implementer", "code-reviewer", "arc-reviewer", "researcher", "ui-designer"} {
		ex, err := e.s.Preview(ctx, brief(role, task.PriorityNormal, "a/**"))
		if err != nil {
			continue
		}
		for _, c := range ex.Candidates {
			held := strings.Contains(c.Skip, "99%")
			isSonnet := e.s.Rules.Profiles[c.Profile].Model == "sonnet"
			if held != isSonnet {
				t.Errorf("%s %s: skip %q", role, c.Profile, c.Skip)
			}
			if isSonnet {
				sonnet++
			}
		}
	}
	if sonnet == 0 {
		t.Fatal("no Sonnet profile was routed, so nothing was checked")
	}
}

func TestReworkNeverReleasesARunningDependentsScope(t *testing.T) {
	e := newEnv(t)
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	e.s.Report(ctx, a.ID, task.SessionID(a.ID), "ok")
	e.s.Close(ctx, a.ID, "o", task.Accepted, "")
	bb := brief("implementer", task.PriorityNormal, "b/**")
	bb.After = []string{a.ID}
	b := submit(t, e, bb, "o")
	e.s.Tick(ctx)
	if get(t, e, b.ID).State != task.Running {
		t.Fatal("setup")
	}
	if err := e.s.Rework(ctx, a.ID, "o"); err != nil {
		t.Fatal(err)
	}
	got := get(t, e, b.ID)
	if got.State != task.Blocked || !strings.Contains(got.Reason, "reworked") {
		t.Fatalf("running dependent must be held, not released: %s %q", got.State, got.Reason)
	}
	c := submit(t, e, brief("implementer", task.PriorityNormal, "b/x"), "o")
	e.s.Tick(ctx)
	if get(t, e, c.ID).State != task.Queued {
		t.Fatal("scope of a still-running process was handed to someone else")
	}
}

func TestReworkRefusesLiveTicket(t *testing.T) {
	e := newEnv(t)
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	if err := e.s.Rework(ctx, a.ID, "o"); err == nil {
		t.Fatal("reworked a running ticket")
	}
	if get(t, e, a.ID).State != task.Running {
		t.Fatal("state changed")
	}
}

func TestBriefTravelsInAPrivateFileNotArgvOrEnv(t *testing.T) {
	e := newEnv(t)
	e.s.BriefDir = filepath.Join(t.TempDir(), "briefs")
	var spec terminal.LaunchSpec
	e.host.LaunchErr = func(s terminal.LaunchSpec) error { spec = s; return nil }
	text := strings.Repeat("secret-material ", 1500)
	b := brief("implementer", task.PriorityNormal, "a/**")
	b.Text = text
	submit(t, e, b, "o")
	e.s.Tick(ctx)
	if strings.Contains(strings.Join(spec.Argv, " ")+strings.Join(spec.Env, " "), "secret-material") {
		t.Fatal("brief text leaked into argv or env")
	}
	var file string
	for _, kv := range spec.Env {
		if strings.HasPrefix(kv, "ACP_BRIEF_FILE=") {
			file = strings.TrimPrefix(kv, "ACP_BRIEF_FILE=")
		}
		if strings.HasPrefix(kv, "ACP_BRIEF=") {
			t.Fatal("ACP_BRIEF env var must not exist")
		}
	}
	fi, err := os.Stat(file)
	if err != nil || fi.Mode().Perm() != 0o600 {
		t.Fatalf("brief file: %v %v", fi, err)
	}
	if d, _ := os.Stat(filepath.Dir(file)); d.Mode().Perm() != 0o700 {
		t.Errorf("brief dir mode %v", d.Mode().Perm())
	}
	if got, _ := os.ReadFile(file); string(got) != text {
		t.Errorf("brief content differs (%d bytes)", len(got))
	}
}

func TestReworkRefusesReportedTicketAndHoldsReportedDependents(t *testing.T) {
	e := newEnv(t)
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	e.s.Report(ctx, a.ID, task.SessionID(a.ID), "done")
	launches := e.host.Launches
	if err := e.s.Rework(ctx, a.ID, "o"); err == nil {
		t.Fatal("reworked a reported ticket whose worker is still alive")
	}
	if got := get(t, e, a.ID); got.State != task.Reported || e.host.Launches != launches {
		t.Fatalf("state %s launches %d", got.State, e.host.Launches)
	}
	e.s.Close(ctx, a.ID, "o", task.Accepted, "")
	bb := brief("implementer", task.PriorityNormal, "b/**")
	bb.After = []string{a.ID}
	b := submit(t, e, bb, "o")
	e.s.Tick(ctx)
	e.s.Report(ctx, b.ID, task.SessionID(b.ID), "done")
	if err := e.s.Rework(ctx, a.ID, "o"); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, b.ID); got.State != task.Blocked {
		t.Fatalf("reported dependent must be held, got %s", got.State)
	}
	c := submit(t, e, brief("implementer", task.PriorityNormal, "b/x"), "o")
	e.s.Tick(ctx)
	if get(t, e, c.ID).State != task.Queued {
		t.Fatal("scope of a live process was released")
	}
	if err := e.s.Close(ctx, b.ID, "o", task.Accepted, ""); err == nil {
		t.Fatal("stale evidence was accepted")
	}
}

func TestReworkRefusesWhileDependentIsLaunching(t *testing.T) {
	e := newEnv(t)
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	e.s.Report(ctx, a.ID, task.SessionID(a.ID), "ok")
	e.s.Close(ctx, a.ID, "o", task.Accepted, "")
	bb := brief("implementer", task.PriorityNormal, "b/**")
	bb.After = []string{a.ID}
	b := submit(t, e, bb, "o")
	e.s.Store.Tx(ctx, func(tx *store.Tx) error { return tx.Reserve(b.ID, "att-x", "claude", "balanced", time.Now()) })
	if err := e.s.Rework(ctx, a.ID, "o"); err == nil || !strings.Contains(err.Error(), "launching") {
		t.Fatalf("got %v", err)
	}
	if get(t, e, a.ID).Generation != 1 {
		t.Fatal("partial rework")
	}
}

func TestOperatorCloseKillsTheRecordedTerminalOnce(t *testing.T) {
	for name, killErr := range map[string]error{"killed": nil, "already gone": terminal.ErrGone} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "owner")
			e.s.Tick(ctx)
			cur := get(t, e, tk.ID)
			var sess store.Session
			e.s.Store.View(ctx, func(tx *store.Tx) (err error) { sess, err = tx.GetSession(task.SessionID(tk.ID)); return })
			host := terminalmock.NewMockHost(gomock.NewController(t))
			host.EXPECT().Kill(gomock.Any(), terminal.Handle{Locator: sess.Locator, Birth: sess.Birth, AttemptID: cur.Attempt}).Return(killErr).Times(1)
			e.s.Host = host
			if err := e.s.OperatorClose(ctx, tk.ID, cur.Attempt, task.DroppedD, "operator decision"); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestBriefFileIsRemovedWhenTheTicketEnds(t *testing.T) {
	e := newEnv(t)
	e.s.BriefDir = filepath.Join(t.TempDir(), "briefs")
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	file := task.BriefFile(e.s.BriefDir, tk.ID)
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("brief file missing while running: %v", err)
	}
	if err := e.s.Close(ctx, tk.ID, "o", task.FailedD, "gave up"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("brief file survived close: %v", err)
	}
}

func TestBriefFileIsRemovedAfterOperatorCloseAndFailedLaunch(t *testing.T) {
	e := newEnv(t)
	e.s.BriefDir = filepath.Join(t.TempDir(), "briefs")
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	cur := get(t, e, a.ID)
	if err := e.s.OperatorClose(ctx, a.ID, cur.Attempt, task.DroppedD, "obsolete"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(task.BriefFile(e.s.BriefDir, a.ID)); !os.IsNotExist(err) {
		t.Fatalf("brief survived operator close: %v", err)
	}
	e.host.LaunchErr = func(terminal.LaunchSpec) error { return errors.New("no tmux") }
	b := submit(t, e, brief("implementer", task.PriorityNormal, "b/**"), "o")
	e.s.Tick(ctx)
	if get(t, e, b.ID).State != task.Failed {
		t.Fatalf("setup: %s", get(t, e, b.ID).State)
	}
	if _, err := os.Stat(task.BriefFile(e.s.BriefDir, b.ID)); !os.IsNotExist(err) {
		t.Fatalf("brief survived a failed launch: %v", err)
	}
}

var ctx = context.Background()

type env struct {
	s    *Scheduler
	host *fake.Host
	path string
	clk  *time.Time
}

func noopArgv(task.Ticket) []string { return []string{"sh", "-c", "true"} }

func newEnv(t *testing.T) *env {
	t.Helper()
	p := filepath.Join(t.TempDir(), "acp.db")
	st, err := store.Open(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	rules, err := config.Defaults()
	if err != nil {
		t.Fatal(err)
	}
	codexOff := false
	claudeOnly := rules.Providers["codex"]
	claudeOnly.Enabled = &codexOff
	rules.Providers["codex"] = claudeOnly
	host := fake.New()
	now := time.Unix(1_700_000_000, 0)
	var n atomic.Int64
	return &env{host: host, path: p, clk: &now, s: &Scheduler{Store: st, Host: host, Rules: rules, Argv: noopArgv,
		Now: func() time.Time { return now }, NewID: func() string { return fmt.Sprintf("%04d", n.Add(1)) }}}
}

func brief(role string, pri task.Priority, paths ...string) task.Brief {
	return task.Brief{Role: role, Text: "do it", Name: "n", Priority: pri, Scope: task.Scope{Paths: append([]string{}, paths...)}}
}

func submit(t *testing.T, e *env, b task.Brief, owner string) task.Ticket {
	t.Helper()
	tk, _, err := e.s.Submit(ctx, SubmitRequest{Brief: b, Owner: owner})
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

func get(t *testing.T, e *env, id string) task.Ticket {
	t.Helper()
	var tk task.Ticket
	if err := e.s.Store.View(ctx, func(tx *store.Tx) (err error) { tk, err = tx.Get(id); return }); err != nil {
		t.Fatal(err)
	}
	return tk
}

func TestLaunchFailureNamesTheRealCause(t *testing.T) {
	e := newEnv(t)
	argvAsked := false
	e.s.Argv = func(task.Ticket) []string { argvAsked = true; return nil }
	e.s.Launchable = func(string) string {
		if argvAsked {
			return `model_ref "x" is not resolved (set models.x)`
		}
		return ""
	}
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	got := get(t, e, tk.ID)
	if got.State != task.Failed || !strings.Contains(got.Reason, `model_ref "x" is not resolved`) {
		t.Fatalf("%s %q", got.State, got.Reason)
	}
}

func TestTickSweepsBriefFilesOfEndedTickets(t *testing.T) {
	e := newEnv(t)
	e.s.BriefDir = filepath.Join(t.TempDir(), "briefs")
	ended := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	live := submit(t, e, brief("implementer", task.PriorityNormal, "b/**"), "o")
	e.s.Tick(ctx)
	if err := e.s.Close(ctx, ended.ID, "o", task.FailedD, "gave up"); err != nil {
		t.Fatal(err)
	}
	stray := task.BriefFile(e.s.BriefDir, ended.ID)
	os.WriteFile(stray, []byte("left behind by a crash"), 0o600)
	e.s.Tick(ctx)
	if _, err := os.Stat(stray); err != nil {
		t.Fatalf("a brief written moments ago was swept (it may belong to a reworked ticket): %v", err)
	}
	old := time.Now().Add(-2 * briefSweepGrace)
	os.Chtimes(stray, old, old)
	unknown := filepath.Join(e.s.BriefDir, "notes.txt")
	os.WriteFile(unknown, []byte("not ours"), 0o600)
	e.s.Tick(ctx)
	if _, err := os.Stat(stray); !os.IsNotExist(err) {
		t.Fatalf("stray brief of an ended ticket survived the sweep: %v", err)
	}
	if _, err := os.Stat(task.BriefFile(e.s.BriefDir, live.ID)); err != nil {
		t.Fatalf("a running ticket's brief was swept: %v", err)
	}
	if _, err := os.Stat(unknown); err != nil {
		t.Fatalf("a file that is not a brief was removed: %v", err)
	}
}

func TestTheCapCountsOnlyWorkersACPLaunched(t *testing.T) {
	e := newEnv(t)
	for name, p := range e.s.Rules.Providers {
		p.MaxSessions = 2
		e.s.Rules.Providers[name] = p
	}
	first := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	submit(t, e, brief("implementer", task.PriorityNormal, "b/**"), "o")
	e.s.Tick(ctx)
	if e.host.Launches != 2 {
		t.Fatalf("launched %d with no ACP workers running and a cap of 2", e.host.Launches)
	}
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		all, _ := tx.List()
		for _, x := range all {
			if x.Provider != "claude" {
				t.Fatalf("setup expects both on claude, got %s", x.Provider)
			}
		}
		return nil
	})
	third := submit(t, e, brief("implementer", task.PriorityNormal, "c/**"), "o")
	e.s.Tick(ctx)
	var got task.Ticket
	e.s.Store.View(ctx, func(tx *store.Tx) error { got, _ = tx.Get(third.ID); return nil })
	if got.State != task.Queued || !strings.Contains(got.Reason, "waiting for a free slot (2/2 claude workers running)") {
		t.Fatalf("state %s reason %q", got.State, got.Reason)
	}
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		cur, _ := tx.Get(first.ID)
		return tx.Move(first.ID, cur.State, task.Dropped, "x")
	})
	e.s.Tick(ctx)
	if e.host.Launches != 3 {
		t.Fatalf("launches %d after a slot freed", e.host.Launches)
	}
}

func TestTickPrunesOldEndedTickets(t *testing.T) {
	e := newEnv(t)
	e.s.BriefDir = t.TempDir()
	e.s.Rules.RetentionDays = 30
	old := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	fresh := submit(t, e, brief("implementer", task.PriorityNormal, "b/**"), "o")
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		tx.Move(old.ID, task.Queued, task.Dropped, "x")
		return tx.Move(fresh.ID, task.Queued, task.Dropped, "x")
	})
	e.s.Tick(ctx)
	exists := func(id string) bool {
		var err error
		e.s.Store.View(ctx, func(tx *store.Tx) error { _, err = tx.Get(id); return nil })
		return err == nil
	}
	if !exists(old.ID) || !exists(fresh.ID) {
		t.Fatal("recent ended tickets pruned")
	}
	*e.clk = e.clk.AddDate(10, 0, 0)
	e.s.Tick(ctx)
	if exists(old.ID) || exists(fresh.ID) {
		t.Fatal("old ended tickets kept")
	}
	e.s.Rules.RetentionDays = 0
	keep := submit(t, e, brief("implementer", task.PriorityNormal, "c/**"), "o")
	e.s.Store.Tx(ctx, func(tx *store.Tx) error { return tx.Move(keep.ID, task.Queued, task.Dropped, "x") })
	*e.clk = e.clk.AddDate(10, 0, 0)
	e.s.Tick(ctx)
	if !exists(keep.ID) {
		t.Fatal("retention_days 0 must keep everything")
	}
}

type racingHost struct {
	*fake.Host
	during func()
}

func (r racingHost) Inventory(c context.Context) ([]terminal.Observation, error) {
	obs, err := r.Host.Inventory(c)
	if r.during != nil {
		r.during()
	}
	return obs, err
}

func TestReconcileDoesNotBlockATicketLaunchedAfterItsInventory(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Host = racingHost{Host: e.host, during: func() {
		if _, err := e.s.Tick(ctx); err != nil {
			t.Fatal(err)
		}
	}}
	if err := e.s.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, tk.ID); got.State != task.Running {
		t.Fatalf("state=%s reason=%q; a launch that raced the inventory was judged lost", got.State, got.Reason)
	}
	e.s.Host = e.host
	*e.clk = e.clk.Add(10 * time.Minute)
	var loc string
	e.s.Store.View(ctx, func(tx *store.Tx) error { s, _ := tx.GetSession(task.SessionID(tk.ID)); loc = s.Locator; return nil })
	e.host.Die(loc)
	if err := e.s.Reconcile(ctx); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, tk.ID); got.State != task.Blocked {
		t.Fatalf("after grace a lost terminal must block, got %s", got.State)
	}
}

func TestTicketIDsAreTimeOrderedUUIDv7(t *testing.T) {
	e := newEnv(t)
	e.s.NewID = nil
	var ids []string
	for i := 0; i < 3; i++ {
		*e.clk = e.clk.Add(time.Second)
		ids = append(ids, submit(t, e, brief("implementer", task.PriorityNormal, fmt.Sprintf("p%d/**", i)), "o").ID)
	}
	for _, id := range ids {
		if len(id) != 36 || id[14] != '7' || !strings.ContainsRune("89ab", rune(id[19])) {
			t.Fatalf("%q is not a UUIDv7", id)
		}
	}
	if !sort.StringsAreSorted(ids) {
		t.Fatalf("IDs do not sort by creation time: %v", ids)
	}
}

func TestNamesAreSlugsAndStayUnique(t *testing.T) {
	e := newEnv(t)
	for i, c := range []struct{ in, want string }{
		{"Fix Bug!", "fix-bug"}, {"fix bug", "fix-bug-2"}, {"fix-bug", "fix-bug-3"}, {"", "implementer"}, {"", "implementer-2"},
	} {
		b := brief("implementer", task.PriorityNormal, fmt.Sprintf("q%d/**", i))
		b.Name = c.in
		if got := submit(t, e, b, "o").Brief.Name; got != c.want {
			t.Fatalf("name %q became %q, want %q", c.in, got, c.want)
		}
	}
}

func TestReworkRequeuesAFailedTicket(t *testing.T) {
	e := newEnv(t)
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.s.Tick(ctx)
	if err := e.s.Close(ctx, a.ID, "o", task.FailedD, "tests failed"); err != nil {
		t.Fatal(err)
	}
	if err := e.s.Rework(ctx, a.ID, "o"); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, a.ID); got.State != task.Queued {
		t.Fatalf("state %s", got.State)
	}
}

func TestWeeklyCeilingOfTheModelHoldsAdmission(t *testing.T) {
	e := newEnv(t)
	e.s.Store.Tx(ctx, func(tx *store.Tx) error {
		if err := tx.PutQuota("claude", "five_hour", 10, e.clk.Add(-time.Minute), e.clk.Add(time.Hour)); err != nil {
			return err
		}
		return tx.PutQuota("claude", "seven_day", 72, e.clk.Add(-time.Minute), e.clk.Add(time.Hour))
	})
	b := brief("implementer", task.PriorityNormal, "a/**")
	ex, err := e.s.Preview(ctx, b)
	if err != nil || ex.Chosen != "" || !strings.Contains(ex.String(), "weekly quota 72% at or above ceiling 70%") {
		t.Fatalf("preview ignored the weekly ceiling: %v\n%s", err, ex)
	}
	tk := submit(t, e, b, "o")
	e.s.Tick(ctx)
	if got := get(t, e, tk.ID); got.State != task.Queued || !strings.Contains(got.Reason, "weekly quota 72%") || e.host.Launches != 0 {
		t.Fatalf("%s %q launches=%d", got.State, got.Reason, e.host.Launches)
	}
}

func alivePanes(t *testing.T, e *env) int {
	t.Helper()
	obs, err := e.host.Inventory(ctx)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, o := range obs {
		if o.Alive {
			n++
		}
	}
	return n
}

func TestTicketDroppedWhileLaunchingLeavesNoWorker(t *testing.T) {
	for name, launchErr := range map[string]error{"launched": nil, "uncertain": terminal.ErrUncertain, "failed": errors.New("no such binary")} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
			e.host.UncertainAfterLaunch = errors.Is(launchErr, terminal.ErrUncertain)
			e.host.LaunchErr = func(terminal.LaunchSpec) error {
				if err := e.s.Close(ctx, tk.ID, "o", task.DroppedD, "not needed"); err != nil {
					t.Error(err)
				}
				if e.host.UncertainAfterLaunch {
					return nil
				}
				return launchErr
			}
			if _, err := e.s.Tick(ctx); err != nil {
				t.Fatal(err)
			}
			if got := get(t, e, tk.ID); got.State != task.Dropped {
				t.Fatalf("state %s", got.State)
			}
			if n := alivePanes(t, e); n != 0 {
				t.Fatalf("%d workers left running", n)
			}
		})
	}
}

func TestSupersededAttemptIsKilledAndLeavesTheNewOneAlone(t *testing.T) {
	e := newEnv(t)
	tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	e.host.LaunchErr = func(terminal.LaunchSpec) error {
		return e.s.Store.Tx(ctx, func(tx *store.Tx) error {
			if err := tx.Move(tk.ID, task.Reserved, task.Queued, "requeued"); err != nil {
				return err
			}
			return tx.Reserve(tk.ID, "att-newer", "claude", tk.Profile, e.s.now())
		})
	}
	if _, err := e.s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, tk.ID); got.State != task.Reserved || got.Attempt != "att-newer" {
		t.Fatalf("%s %s", got.State, got.Attempt)
	}
	if n := alivePanes(t, e); n != 0 {
		t.Fatalf("%d stale workers left running", n)
	}
}

func TestTicketDroppedBeforeItsLaunchIsNotLaunched(t *testing.T) {
	e := newEnv(t)
	submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	second := submit(t, e, brief("implementer", task.PriorityNormal, "b/**"), "o")
	e.host.LaunchErr = func(terminal.LaunchSpec) error {
		if e.host.Launches == 0 {
			return e.s.Close(ctx, second.ID, "o", task.DroppedD, "not needed")
		}
		return nil
	}
	got, err := e.s.Tick(ctx)
	if err != nil || len(got) != 1 {
		t.Fatal(got, err)
	}
	if e.host.Launches != 1 {
		t.Fatalf("launches %d", e.host.Launches)
	}
}

func TestClosingAnUncertainTicketKillsItsPane(t *testing.T) {
	for name, closeIt := range map[string]func(e *env, id, attempt string) error{
		"owner":    func(e *env, id, _ string) error { return e.s.Close(ctx, id, "o", task.DroppedD, "x") },
		"operator": func(e *env, id, a string) error { return e.s.OperatorClose(ctx, id, a, task.DroppedD, "x") },
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.host.UncertainAfterLaunch = true
			tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
			e.s.Tick(ctx)
			got := get(t, e, tk.ID)
			if got.State != task.Uncertain || alivePanes(t, e) != 1 {
				t.Fatal(got.State, alivePanes(t, e))
			}
			if err := closeIt(e, tk.ID, got.Attempt); err != nil {
				t.Fatal(err)
			}
			if n := alivePanes(t, e); n != 0 {
				t.Fatalf("%d workers left running", n)
			}
		})
	}
}

func TestReworkedDependentWaitsForTheNewGenerationThenRuns(t *testing.T) {
	e := newEnv(t)
	a := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
	bb := brief("implementer", task.PriorityNormal, "b/**")
	bb.After = []string{a.ID}
	b := submit(t, e, bb, "o")
	accept := func() {
		e.s.Tick(ctx)
		e.s.Report(ctx, a.ID, task.SessionID(a.ID), "ok")
		if err := e.s.Close(ctx, a.ID, "o", task.Accepted, ""); err != nil {
			t.Fatal(err)
		}
	}
	accept()
	if err := e.s.Rework(ctx, a.ID, "o"); err != nil {
		t.Fatal(err)
	}
	if got := get(t, e, b.ID); got.State != task.Stale {
		t.Fatalf("dependent %s", got.State)
	}
	accept()
	if err := e.s.Close(ctx, b.ID, "o", task.FailedD, "stale"); err != nil && get(t, e, b.ID).State != task.Stale {
		t.Fatal(err)
	}
	if err := e.s.Rework(ctx, b.ID, "o"); err != nil {
		t.Fatal(err)
	}
	e.s.Tick(ctx)
	if got := get(t, e, b.ID); got.State != task.Running {
		t.Fatalf("reworked dependent is %s: %s", got.State, got.Reason)
	}
}

func TestAFailedKillKeepsTheTicketAndItsScope(t *testing.T) {
	for name, closeIt := range map[string]func(e *env, id, attempt string) error{
		"owner":    func(e *env, id, _ string) error { return e.s.Close(ctx, id, "o", task.DroppedD, "x") },
		"operator": func(e *env, id, a string) error { return e.s.OperatorClose(ctx, id, a, task.DroppedD, "x") },
	} {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			tk := submit(t, e, brief("implementer", task.PriorityNormal, "a/**"), "o")
			e.s.Tick(ctx)
			attempt := get(t, e, tk.ID).Attempt
			e.host.KillErr = errors.New("tmux broke")
			if err := closeIt(e, tk.ID, attempt); err == nil {
				t.Fatal("close succeeded without stopping the worker")
			}
			if got := get(t, e, tk.ID); got.State != task.Running {
				t.Fatalf("scope freed while the worker lives: %s", got.State)
			}
			e.host.KillErr = nil
			if err := closeIt(e, tk.ID, attempt); err != nil {
				t.Fatal(err)
			}
			if got := get(t, e, tk.ID); got.State != task.Dropped || alivePanes(t, e) != 0 {
				t.Fatal(got.State, alivePanes(t, e))
			}
		})
	}
}

func TestWriteScopeReasonNamesTheHoldingTicket(t *testing.T) {
	e := newEnv(t)
	first := brief("implementer", task.Priority(0), "a/**")
	first.Name = "cost-column"
	a := submit(t, e, first, "o")
	b := submit(t, e, brief("implementer", task.Priority(0), "a/**"), "o")
	if _, err := e.s.Tick(ctx); err != nil {
		t.Fatal(err)
	}
	want := "write scope overlaps " + a.ID + " (cost-column)"
	if got := get(t, e, b.ID).Reason; got != want {
		t.Fatalf("reason %q, want %q", got, want)
	}
}

func TestTickReportsAReasonThatCannotBeSaved(t *testing.T) {
	e := newEnv(t)
	submit(t, e, brief("implementer", task.Priority(0), "a/**"), "o")
	submit(t, e, brief("implementer", task.Priority(0), "a/**"), "o")
	db, err := sql.Open("sqlite", e.path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := db.Exec(`CREATE TRIGGER no_reason BEFORE UPDATE OF reason ON tickets WHEN NEW.reason LIKE 'write scope%' BEGIN SELECT RAISE(ABORT, 'reason refused'); END`); err != nil {
		t.Fatal(err)
	}
	if _, err := e.s.Tick(ctx); err == nil || !strings.Contains(err.Error(), "reason refused") {
		t.Fatalf("got %v", err)
	}
}
