package usage

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"acp/internal/types"
)

func quota(pool string, pct int, at, resets time.Time) types.UsageQuota {
	return types.UsageQuota{Pool: pool, Percent: pct, At: at.UTC(), Resets: resets.UTC()}
}

func TestClaudeQuota(t *testing.T) {
	at := time.Date(2026, 12, 16, 19, 7, 0, 0, time.UTC)
	r5 := time.Date(2026, 12, 16, 19, 40, 0, 0, time.UTC)
	r7 := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name, in string
		want     []types.UsageQuota
	}{
		{"both windows", `{"oauthAccount":{"x":1},"cachedUsageUtilization":{"fetchedAtMs":1797448020000,"utilization":{
			"five_hour":{"utilization":62,"resets_at":"2026-12-16T19:40:00+00:00"},
			"seven_day":{"utilization":57,"resets_at":"2026-12-21T14:00:00+00:00"},"seven_day_opus":null}}}`,
			[]types.UsageQuota{quota("five_hour", 62, at, r5), quota("seven_day", 57, at, r7)}},
		{"one window missing", `{"cachedUsageUtilization":{"fetchedAtMs":1797448020000,"utilization":{"five_hour":null,"seven_day":{"utilization":57.2,"resets_at":"2026-12-21T14:00:00+00:00"}}}}`,
			[]types.UsageQuota{quota("seven_day", 58, at, r7)}},
		{"over 100 is clamped", `{"cachedUsageUtilization":{"fetchedAtMs":1797448020000,"utilization":{"seven_day":{"utilization":104,"resets_at":"2026-12-21T14:00:00+00:00"}}}}`,
			[]types.UsageQuota{quota("seven_day", 100, at, r7)}},
		{"no cache key", `{"numStartups":4}`, nil},
		{"no fetch time", `{"cachedUsageUtilization":{"utilization":{"seven_day":{"utilization":1,"resets_at":"2026-12-21T14:00:00+00:00"}}}}`, nil},
		{"half written file", `{"cachedUsageUtil`, nil},
	} {
		if got := ClaudeQuota([]byte(tc.in)); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", tc.name, got, tc.want)
		}
	}
}

func TestAgyQuota(t *testing.T) {
	now := time.Date(2026, 12, 16, 19, 7, 0, 0, time.UTC)
	in := `{"status":"SUCCESS","command":{"name":"usage","data":{"groups":[
		{"name":"Other Models","buckets":[{"window":"weekly","remaining_fraction":0.01,"reset_time":"2026-12-21T15:35:34Z"}]},
		{"name":"Gemini Models","buckets":[
			{"window":"weekly","remaining_fraction":0.6095458269119263,"reset_time":"2026-12-21T15:35:34Z"},
			{"window":"5h","remaining_fraction":1,"reset_time":"2026-12-17T00:35:49Z"},
			{"window":"monthly","remaining_fraction":0.5,"reset_time":"2026-12-31T00:00:00Z"}]}]}}}`
	want := []types.UsageQuota{
		quota("seven_day", 40, now, time.Date(2026, 12, 21, 15, 35, 34, 0, time.UTC)),
		quota("five_hour", 0, now, time.Date(2026, 12, 17, 0, 35, 49, 0, time.UTC)),
	}
	if got := AgyQuota([]byte(in), now); !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
	for _, bad := range []string{``, `not json`, `{"status":"ERROR"}`, `{"status":"SUCCESS"}`} {
		if got := AgyQuota([]byte(bad), now); got != nil {
			t.Errorf("%q: got %+v", bad, got)
		}
	}
}

func TestCodexQuota(t *testing.T) {
	at := time.Date(2026, 12, 16, 10, 0, 0, 0, time.UTC)
	event := func(ts, limits string) string {
		return `{"timestamp":"` + ts + `","type":"event_msg","payload":{"type":"token_count","rate_limits":` + limits + `}}` + "\n"
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		want  []types.UsageQuota
	}{
		{"epoch resets", map[string]string{"2026/12/16/rollout-a.jsonl": event("2026-12-16T10:00:00Z", `{"primary":{"used_percent":31.5,"window_minutes":300,"resets_at":1797430000},"secondary":{"used_percent":12,"window_minutes":10080,"resets_at":1797900000}}`)},
			[]types.UsageQuota{quota("five_hour", 32, at, time.Unix(1797430000, 0)), quota("seven_day", 12, at, time.Unix(1797900000, 0))}},
		{"relative reset counts from the event", map[string]string{"2026/12/16/rollout-a.jsonl": event("2026-12-16T10:00:00Z", `{"primary":{"used_percent":5,"window_minutes":300,"resets_in_seconds":600}}`)},
			[]types.UsageQuota{quota("five_hour", 5, at, at.Add(10*time.Minute))}},
		{"weekly only, in primary", map[string]string{"2026/12/16/rollout-a.jsonl": event("2026-12-16T10:00:00Z", `{"primary":{"used_percent":9,"window_minutes":10080,"resets_at":1797900000},"secondary":null}`)},
			[]types.UsageQuota{quota("seven_day", 9, at, time.Unix(1797900000, 0))}},
		{"last event with limits wins", map[string]string{"2026/12/16/rollout-a.jsonl": event("2026-12-16T09:00:00Z", `{"primary":{"used_percent":1,"window_minutes":300,"resets_at":1797430000}}`) +
			event("2026-12-16T10:00:00Z", `{"primary":{"used_percent":2,"window_minutes":300,"resets_at":1797430000}}`) + event("2026-12-16T11:00:00Z", `null`) + "garbage\n"},
			[]types.UsageQuota{quota("five_hour", 2, at, time.Unix(1797430000, 0))}},
		{"nothing", map[string]string{"notes.txt": "x"}, nil},
	} {
		dir := t.TempDir()
		for name, body := range tc.files {
			p := filepath.Join(dir, "sessions", name)
			os.MkdirAll(filepath.Dir(p), 0o755)
			os.WriteFile(p, []byte(body), 0o644)
		}
		if got := CodexQuota(dir); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", tc.name, got, tc.want)
		}
	}
}

func TestCodexQuotaPicksTheNewestFileByModTime(t *testing.T) {
	dir := t.TempDir()
	write := func(name, pct string, mod time.Time) {
		p := filepath.Join(dir, "sessions", name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(`{"timestamp":"2026-12-16T10:00:00Z","payload":{"type":"token_count","rate_limits":{"primary":{"used_percent":`+pct+`,"window_minutes":300,"resets_at":1797430000}}}}`+"\n"), 0o644)
		os.Chtimes(p, mod, mod)
	}
	now := time.Now()
	write("2026/12/17/rollout-older.jsonl", "10", now.Add(-time.Hour))
	write("2026/12/16/rollout-newer.jsonl", "20", now)
	if got := CodexQuota(dir); len(got) != 1 || got[0].Percent != 20 {
		t.Fatalf("%+v", got)
	}
}

func TestGrokQuota(t *testing.T) {
	now := time.Date(2026, 12, 18, 12, 0, 0, 0, time.UTC)
	resets := time.Date(2026, 12, 25, 8, 7, 54, 0, time.UTC)
	ok := `{"status":"ok","plan":"Plus","period":"weekly","usedPercent":48.557,"resetsAt":"2026-12-25T08:07:54Z","partialFailure":null}`
	got := GrokQuota([]byte(ok), now)
	want := []types.UsageQuota{quota("seven_day", 49, now, resets)}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v want %+v", got, want)
	}
	for name, body := range map[string]string{
		"not json":        `grok: usage service not running`,
		"status not ok":   `{"status":"error","period":"weekly","usedPercent":10,"resetsAt":"2026-12-25T08:07:54Z"}`,
		"other period":    `{"status":"ok","period":"daily","usedPercent":10,"resetsAt":"2026-12-25T08:07:54Z"}`,
		"no reset":        `{"status":"ok","period":"weekly","usedPercent":10}`,
		"percent missing": `{"status":"ok","period":"weekly","resetsAt":"2026-12-25T08:07:54Z"}`,
		"partial failure": `{"status":"ok","period":"weekly","usedPercent":10,"resetsAt":"2026-12-25T08:07:54Z","partialFailure":"billing unavailable"}`,
	} {
		if got := GrokQuota([]byte(body), now); got != nil {
			t.Errorf("%s: want no reading, got %+v", name, got)
		}
	}
	if got := GrokQuota([]byte(`{"status":"ok","period":"weekly","usedPercent":140,"resetsAt":"2026-12-25T08:07:54Z"}`), now); len(got) != 1 || got[0].Percent != 100 {
		t.Errorf("percent must be clamped to 100: %+v", got)
	}
}
