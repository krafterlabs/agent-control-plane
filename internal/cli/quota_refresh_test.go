package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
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

func statusLineFile(t *testing.T, acpHome, body string, written time.Time) string {
	t.Helper()
	path := filepath.Join(acpHome, "quota", "claude-statusline.json")
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(path, written, written); err != nil {
		t.Fatal(err)
	}
	return path
}

func statusLineBody(five, week int) string {
	return fmt.Sprintf(`{"five_hour":{"used_percentage":%d,"resets_at":%d},"seven_day":{"used_percentage":%d,"resets_at":%d}}`,
		five, time.Now().Add(time.Hour).Unix(), week, time.Now().Add(48*time.Hour).Unix())
}

func TestQuotaPrefersAFreshStatusLineFileAndRunsNothing(t *testing.T) {
	h, home, calls := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	claudeCache(t, home, time.Now().Add(-48*time.Hour), 1, 2)
	statusLineFile(t, h.env["ACP_HOME"], statusLineBody(31, 44), time.Now().Add(-time.Minute))
	_, out, _ := h.run("quota")
	if !strings.Contains(out, "31%") || !strings.Contains(out, "44%") || len(*calls) != 0 {
		t.Fatalf("want the status line reading with no refresh (%v):\n%s", *calls, out)
	}
}

func TestQuotaReadsTheStatusLineFileWithoutClaudesOwnFile(t *testing.T) {
	h, _, calls := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	statusLineFile(t, h.env["ACP_HOME"], statusLineBody(31, 44), time.Now())
	_, out, _ := h.run("quota")
	if !strings.Contains(out, "44%") || len(*calls) != 0 {
		t.Fatalf("(%v):\n%s", *calls, out)
	}
}

func TestQuotaKeepsTheSonnetWeekBesideTheStatusLineReading(t *testing.T) {
	h, home, _ := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	body := fmt.Sprintf(`{"cachedUsageUtilization":{"fetchedAtMs":%d,"utilization":{"seven_day_sonnet":{"utilization":27,"resets_at":%q}}}}`,
		time.Now().Add(-time.Hour).UnixMilli(), time.Now().Add(48*time.Hour).Format(time.RFC3339))
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	statusLineFile(t, h.env["ACP_HOME"], statusLineBody(31, 44), time.Now())
	_, out, _ := h.run("quota")
	for _, want := range []string{"week (Sonnet)", "27%", "44%"} {
		if !strings.Contains(out, want) {
			t.Errorf("acp quota lacks %q:\n%s", want, out)
		}
	}
}

func TestQuotaIgnoresAStatusLineFileItCannotTrust(t *testing.T) {
	for _, tc := range []struct {
		name  string
		write func(t *testing.T, acpHome string)
	}{
		{"stale", func(t *testing.T, d string) {
			statusLineFile(t, d, statusLineBody(91, 92), time.Now().Add(-time.Hour))
		}},
		{"dated in the future", func(t *testing.T, d string) {
			statusLineFile(t, d, statusLineBody(91, 92), time.Now().Add(time.Hour))
		}},
		{"bad", func(t *testing.T, d string) { statusLineFile(t, d, "{", time.Now()) }},
		{"oversized", func(t *testing.T, d string) {
			statusLineFile(t, d, statusLineBody(91, 92)+strings.Repeat(" ", 1<<20), time.Now())
		}},
		{"a directory", func(t *testing.T, d string) {
			if err := os.MkdirAll(filepath.Join(d, "quota", "claude-statusline.json"), 0o700); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h, home, _ := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
			claudeCache(t, home, time.Now().Add(-time.Minute), 62, 57)
			tc.write(t, h.env["ACP_HOME"])
			_, out, _ := h.run("quota")
			if !strings.Contains(out, "57%") || strings.Contains(out, "92%") {
				t.Fatalf("want today's reading:\n%s", out)
			}
		})
	}
}

func TestQuotaKeepsAValidReadingWhenTheStatusLineWindowsHaveExpired(t *testing.T) {
	h, home, _ := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	claudeCache(t, home, time.Now().Add(-time.Minute), 62, 95)
	past := time.Now().Add(-time.Hour).Unix()
	statusLineFile(t, h.env["ACP_HOME"], fmt.Sprintf(`{"five_hour":{"used_percentage":1,"resets_at":%d},"seven_day":{"used_percentage":2,"resets_at":%d}}`, past, past), time.Now())
	_, out, _ := h.run("quota")
	if !strings.Contains(out, "95%") || !strings.Contains(out, "62%") {
		t.Fatalf("expired status line windows hid a valid reading:\n%s", out)
	}
}

func TestQuotaKeepsTheCachedSonnetWeekAfterAUsageRead(t *testing.T) {
	h, home, calls := quotaHarness(t, func(string, []string) ([]byte, error) {
		return []byte(`{"type":"result","result":"Current session: 11% used · resets 11:59pm (UTC)\nCurrent week (all models): 22% used · resets 11:59pm (UTC)"}`), nil
	})
	body := fmt.Sprintf(`{"cachedUsageUtilization":{"fetchedAtMs":%d,"utilization":{"seven_day_sonnet":{"utilization":99,"resets_at":%q}}}}`,
		time.Now().Add(-48*time.Hour).UnixMilli(), time.Now().Add(48*time.Hour).UTC().Format(time.RFC3339))
	if err := os.WriteFile(filepath.Join(home, ".claude.json"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	_, out, _ := h.run("quota")
	if len(*calls) == 0 || !strings.Contains(out, "99%") {
		t.Fatalf("the Sonnet week was lost after /usage (%v):\n%s", *calls, out)
	}
}

func TestQuotaDoesNotBlockOnAStatusLinePipe(t *testing.T) {
	h, home, _ := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	claudeCache(t, home, time.Now().Add(-time.Minute), 62, 57)
	dir := filepath.Join(h.env["ACP_HOME"], "quota")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Mkfifo(filepath.Join(dir, "claude-statusline.json"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, out, _ := h.run("quota"); !strings.Contains(out, "57%") {
		t.Fatalf("want today's reading:\n%s", out)
	}
}

func TestQuotaKeepsAStatusLineOnlyPoolAfterAUsageRead(t *testing.T) {
	h, _, _ := quotaHarness(t, func(string, []string) ([]byte, error) {
		return []byte(`{"type":"result","result":"Current session: 11% used · resets 11:59pm (UTC)\nCurrent week (all models): 22% used · resets 11:59pm (UTC)"}`), nil
	})
	if err := os.WriteFile(filepath.Join(h.env["HOME"], ".claude.json"), []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	statusLineFile(t, h.env["ACP_HOME"], fmt.Sprintf(`{"seven_day_sonnet":{"used_percentage":77,"resets_at":%d}}`, time.Now().Add(time.Hour).Unix()), time.Now())
	if _, out, _ := h.run("quota"); !strings.Contains(out, "77%") {
		t.Fatalf("the status line reading was lost after /usage:\n%s", out)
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

func TestQuotaReadsTheUsageCommandOutputWhenClaudeLeavesItsFileStale(t *testing.T) {
	out := `{"is_error":false,"total_cost_usd":0,"result":"Current session: 39% used · resets 11pm (UTC)\nCurrent week (all models): 67% used · resets Dec 22 at 5:30pm (Asia/Calcutta)\n"}`
	h, home, calls := quotaHarness(t, func(string, []string) ([]byte, error) { return []byte(out), nil })
	claudeCache(t, home, time.Now().Add(-25*time.Hour), 10, 52)
	_, got, _ := h.run("quota")
	if len(*calls) != 1 || !strings.Contains(got, "67%") || !strings.Contains(got, "39%") || strings.Contains(got, "52%") {
		t.Fatalf("the /usage output must replace the stale file reading (%v):\n%s", *calls, got)
	}
}

func TestQuotaDoesNotRetryAFailedReadAtOnce(t *testing.T) {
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

func TestQuotaRetriesAFailedReadAfterAShortWaitOnly(t *testing.T) {
	for name, tc := range map[string]struct {
		err  error
		want int
	}{"failed": {errors.New("offline"), 2}, "succeeded": {nil, 1}} {
		t.Run(name, func(t *testing.T) {
			h, home, calls := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, tc.err })
			claudeCache(t, home, time.Now().Add(-48*time.Hour), 41, 54)
			h.run("quota")
			stamp := filepath.Join(h.env["ACP_HOME"], "quota", "claude.stamp")
			fi, err := os.Stat(stamp)
			if err != nil {
				t.Fatal(err)
			}
			earlier := fi.ModTime().Add(-2 * time.Minute)
			if err := os.Chtimes(stamp, earlier, earlier); err != nil {
				t.Fatal(err)
			}
			h.run("quota")
			if len(*calls) != tc.want {
				t.Fatalf("want %d calls, got %v", tc.want, *calls)
			}
		})
	}
}

func TestQuotaRefreshFlagSkipsTheStampAndTheCacheAge(t *testing.T) {
	h, home, calls := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	claudeCache(t, home, time.Now().Add(-48*time.Hour), 41, 54)
	h.run("quota")
	h.run("quota", "--refresh")
	claudeCache(t, home, time.Now().Add(-time.Minute), 62, 57)
	if code, _, errs := h.run("quota", "--json", "--refresh"); code != ExitOK {
		t.Fatal(errs)
	}
	if len(*calls) != 3 {
		t.Fatalf("want three reads, got %v", *calls)
	}
}

func TestQuotaRefreshFlagStillTrustsAFreshStatusLine(t *testing.T) {
	h, home, calls := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	claudeCache(t, home, time.Now().Add(-48*time.Hour), 1, 2)
	statusLineFile(t, h.env["ACP_HOME"], statusLineBody(31, 44), time.Now().Add(-time.Minute))
	_, out, _ := h.run("quota", "--refresh")
	if !strings.Contains(out, "44%") || len(*calls) != 0 {
		t.Fatalf("(%v):\n%s", *calls, out)
	}
}

func TestQuotaRefreshFlagIsInHelpAndCompletion(t *testing.T) {
	h := newHarness(t)
	if _, out, _ := h.run("quota", "-h"); !strings.Contains(out, "[--refresh]") || !strings.Contains(out, "-refresh") {
		t.Fatalf("help:\n%s", out)
	}
	if _, out, _ := h.run("__complete", "quota", "--r"); strings.TrimSpace(out) != "--refresh" {
		t.Fatalf("completion %q", out)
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

func TestQuotaReadsGroksWeeklyFigureForAGenericProvider(t *testing.T) {
	h := newHarness(t)
	rules := strings.Replace(testRules, "providers:\n", "providers:\n  grok-impl: {adapter: generic, max_sessions: 2, quota_source: grok, command: [sh, -c, exit 0]}\n", 1)
	if err := os.WriteFile(filepath.Join(h.home, "config.yml"), []byte(rules), 0o644); err != nil {
		t.Fatal(err)
	}
	h.env["HOME"] = t.TempDir()
	var calls []string
	old := quotaCommand
	quotaCommand = func(_ context.Context, _ string, name string, args ...string) ([]byte, error) {
		calls = append(calls, name+" "+strings.Join(args, " "))
		reset := time.Now().Add(72 * time.Hour).UTC().Format(time.RFC3339)
		return []byte(`{"status":"ok","plan":"Plus","period":"weekly","usedPercent":48.5,"resetsAt":"` + reset + `","partialFailure":null}`), nil
	}
	t.Cleanup(func() { quotaCommand = old })
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatal(errs)
	}
	_, out, _ := h.run("quota")
	if !strings.Contains(out, "grok-impl") || !strings.Contains(out, "49%") {
		t.Fatalf("acp quota lacks the grok weekly figure:\n%s", out)
	}
	if len(calls) != 1 || calls[0] != "grok usage --json" {
		t.Fatalf("calls %v", calls)
	}
}

func TestQuotaNeverRunsAVendorCommandTwiceAtOnce(t *testing.T) {
	var h *harness
	nested := false
	h, home, calls := quotaHarness(t, func(string, []string) ([]byte, error) {
		if !nested {
			nested = true
			h.run("quota", "--refresh")
		}
		return nil, nil
	})
	claudeCache(t, home, time.Now().Add(-48*time.Hour), 41, 54)
	h.run("quota", "--refresh")
	if len(*calls) != 1 {
		t.Fatalf("want one run while it is in flight, got %v", *calls)
	}
	h.run("quota", "--refresh")
	if len(*calls) != 2 {
		t.Fatalf("the lock was not released: %v", *calls)
	}
}
