package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func claudeCache(t *testing.T, home string, fetched time.Time, five, week int) {
	t.Helper()
	body := fmt.Sprintf(`{"cachedUsageUtilization":{"fetchedAtMs":%d,"utilization":{"five_hour":{"utilization":%d,"resets_at":%q},"seven_day":{"utilization":%d,"resets_at":%q}}}}`,
		fetched.UnixMilli(), five, time.Now().Add(time.Hour).Format(time.RFC3339), week, time.Now().Add(48*time.Hour).Format(time.RFC3339))
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func quotaHarness(t *testing.T, run func(name string, args []string) ([]byte, error)) (*harness, string, *[]string) {
	t.Helper()
	h := newHarness(t)
	rules := strings.Replace(testRules, "providers:\n", "providers:\n  claude: {adapter: claude, max_sessions: 3, quota_ceiling_pct: 90}\n", 1)
	if err := os.WriteFile(filepath.Join(h.home, "config.yml"), []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	h.env["HOME"] = home
	var calls []string
	old := quotaCommand
	quotaCommand = func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		return run(name, args)
	}
	t.Cleanup(func() { quotaCommand = old })
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatal(errs)
	}
	return h, home, &calls
}

func TestQuotaReadsClaudesOwnFileWithoutRunningAnythingWhenFresh(t *testing.T) {
	h, home, calls := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	claudeCache(t, home, time.Now().Add(-time.Minute), 62, 57)
	_, out, _ := h.run("quota")
	for _, want := range []string{"claude", "5h", "62%", "week", "57%", "resets", "as of 1m"} {
		if !strings.Contains(out, want) {
			t.Errorf("acp quota lacks %q:\n%s", want, out)
		}
	}
	if len(*calls) != 0 {
		t.Fatalf("a fresh file must not trigger a refresh: %v", *calls)
	}
}

func TestQuotaAsksClaudeToRefreshAStaleFile(t *testing.T) {
	var home string
	h, dir, calls := quotaHarness(t, func(string, []string) ([]byte, error) {
		claudeCache(t, home, time.Now(), 63, 57)
		return nil, nil
	})
	home = dir
	claudeCache(t, home, time.Now().Add(-48*time.Hour), 1, 0)
	_, out, _ := h.run("quota")
	if !strings.Contains(out, "63%") {
		t.Fatalf("stale file was not refreshed:\n%s", out)
	}
	if len(*calls) != 1 || (*calls)[0] != "claude -p /usage --output-format json --no-session-persistence" {
		t.Fatalf("%v", *calls)
	}
}

func TestQuotaRefreshRunsOncePerIntervalEvenWhenItFails(t *testing.T) {
	h, home, calls := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, errors.New("offline") })
	claudeCache(t, home, time.Now().Add(-48*time.Hour), 41, 54)
	h.run("quota")
	_, out, _ := h.run("quota")
	if len(*calls) != 1 {
		t.Fatalf("want one attempt, got %v", *calls)
	}
	if !strings.Contains(out, "41%") || !strings.Contains(out, "as of 48h") {
		t.Fatalf("a failed refresh must keep the old reading and its real age:\n%s", out)
	}
}

func TestQuotaRunsNothingWhenTheToolIsNotThere(t *testing.T) {
	h, _, calls := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	_, out, _ := h.run("quota")
	if len(*calls) != 0 || !strings.Contains(out, "no readings") {
		t.Fatalf("%v\n%s", *calls, out)
	}
}

func TestTickRefreshesQuota(t *testing.T) {
	h, home, _ := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	claudeCache(t, home, time.Now().Add(-time.Minute), 62, 57)
	if code, _, errs := h.run("tick"); code != ExitOK {
		t.Fatal(errs)
	}
	_, out, _ := h.run("state")
	if !strings.Contains(out, "57%") {
		t.Fatalf("tick did not pick up the reading:\n%s", out)
	}
}

func TestDashboardQuotaRefreshNeverBlocksOrOverlaps(t *testing.T) {
	q := &quotaTimer{}
	release, started := make(chan struct{}), make(chan struct{}, 2)
	slow := func() { started <- struct{}{}; <-release }
	t0 := time.Now()
	q.start(slow)
	q.start(slow)
	if time.Since(t0) > time.Second {
		t.Fatal("start waited for the refresh")
	}
	<-started
	select {
	case <-started:
		t.Fatal("a second refresh ran while the first was still going")
	case <-time.After(100 * time.Millisecond):
	}
	close(release)
}
