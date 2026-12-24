package cli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"acp/internal/store"
	"acp/internal/task"
)

func TestLaunchReviewCopiesTheWorkIntoAReadOnlyTicket(t *testing.T) {
	h := newHarness(t)
	rules := testRules + "  code-reviewer: [gen]\n"
	if err := os.WriteFile(filepath.Join(h.home, "config.yml"), []byte(rules), 0o600); err != nil {
		t.Fatal(err)
	}
	underDashboard(t, h)
	dir := t.TempDir()
	if code, _, errs := h.run("launch", "implementer", "--operator", "--cwd", dir, "--name", "work", "--text", "add the flag"); code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
	work := listTickets(t, h)[0]
	if err := ledger(t, h).Tx(context.Background(), func(tx *store.Tx) error {
		if err := tx.Move(work.ID, work.State, task.Reported, ""); err != nil {
			return err
		}
		return tx.Event(work.ID, "report", "tests passed")
	}); err != nil {
		t.Fatal(err)
	}
	for _, extra := range [][]string{{"--paths", "a"}, {"--worktree"}, {"--receipt", "r"}} {
		if code, _, _ := h.run(append([]string{"launch", "code-reviewer", "--operator", "--review", "work"}, extra...)...); code != ExitUsage {
			t.Fatalf("%v was accepted: %d", extra, code)
		}
	}
	if code, _, errs := h.run("launch", "code-reviewer", "--operator", "--review", "work"); code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
	all := listTickets(t, h)
	if err := ledger(t, h).Tx(context.Background(), func(tx *store.Tx) error {
		return tx.Event(work.ID, "review", "fail "+work.Attempt+" r1")
	}); err != nil {
		t.Fatal(err)
	}
	if _, out, _ := h.run("state", "--json"); !strings.Contains(out, `"review": "fail"`) {
		t.Fatalf("state does not show the verdict: %s", out)
	}
	if len(all) != 2 {
		t.Fatalf("%d tickets", len(all))
	}
	r := all[1]
	if !r.Brief.Scope.ReadOnly() || r.Owner != work.Owner || r.Brief.CWD != work.Brief.CWD || r.Brief.Name != "review-work" {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{"add the flag", "tests passed", "--verdict pass|fail"} {
		if !strings.Contains(r.Brief.Text, want) {
			t.Fatalf("the brief misses %q: %s", want, r.Brief.Text)
		}
	}
}

func TestConfigSetRefusesAnUnknownReviewRole(t *testing.T) {
	h := newHarness(t)
	if code, _, errs := h.run("config", "set", "review_required", "[implementor]"); code == ExitOK || !strings.Contains(errs, "unknown role") {
		t.Fatalf("a typo was written: %d %q", code, errs)
	}
	if code, _, errs := h.run("config", "set", "review_required", "[implementer]"); code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
}
