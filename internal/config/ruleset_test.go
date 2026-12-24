package config

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"acp/internal/task"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestDefaultsValid(t *testing.T) {
	r, err := Defaults()
	if err != nil {
		t.Fatal(err)
	}
	if r.Dashboard.Port != 6900 {
		t.Fatalf("dashboard port %d", r.Dashboard.Port)
	}
	if first, again := r.Generation(), r.Generation(); first != again || len(first) != 12 {
		t.Fatal("generation unstable")
	}
}

func TestDashboardPortValidation(t *testing.T) {
	for _, yaml := range []string{"dashboard: {port: 0}\n", "dashboard: {port: 65536}\n"} {
		_, err := Parse([]byte(yaml))
		if err == nil || !strings.Contains(err.Error(), "dashboard.port") || !strings.Contains(err.Error(), "outside 1..65535") {
			t.Fatalf("yaml %q err=%v", yaml, err)
		}
	}
}

func TestKeepAwakeDefaultsToAskAndRejectsOtherWords(t *testing.T) {
	r, err := Defaults()
	if err != nil || r.KeepAwake != "ask" {
		t.Fatalf("default keep_awake %q err %v", r.KeepAwake, err)
	}
	for _, v := range []string{"yes", "no", "ask"} {
		if _, err := Parse([]byte("keep_awake: " + v + "\n")); err != nil {
			t.Fatalf("keep_awake %s refused: %v", v, err)
		}
	}
	if _, err := Parse([]byte("keep_awake: maybe\n")); err == nil || !strings.Contains(err.Error(), "keep_awake") {
		t.Fatalf("keep_awake maybe err=%v", err)
	}
}

func TestInvalid(t *testing.T) {
	cases := map[string]struct{ yaml, want string }{
		"unknown key":       {"version: 1\nbogus: 1\n", "invalid keys: bogus"},
		"duplicate key":     {"version: 1\nversion: 1\n", "already defined"},
		"dangling profile":  {"routes:\n  implementer:\n    small: [nope]\n", `unknown profile "nope"`},
		"dangling provider": {"profiles:\n  x: {provider: ghost, model: m, effort: low, access: read_only}\n", `unknown provider "ghost"`},
		"bad band":          {"scoring:\n  bands:\n    small: [0, 3]\n", "not contiguous"},
		"zero cap":          {"providers:\n  claude: {adapter: claude, max_sessions: 0}\n", "max_sessions must be positive"},
		"bad effort":        {"profiles:\n  fast: {provider: claude, model: haiku, effort: turbo, access: read_only}\n", "unsupported by adapter"},
		"gemini effort":     {"providers:\n  gemini: {adapter: gemini, enabled: true, max_sessions: 1}\nprofiles:\n  g: {provider: gemini, model: m, effort: high, access: read_only}\n", "unsupported by adapter"},
		"bad access":        {"profiles:\n  fast: {provider: claude, model: haiku, access: root}\n", "must be read_only"},
		"bad version":       {"version: 2\n", "unsupported version"},
		"not yaml":          {"version: [", "ruleset:"},
		"weak type":         {"providers:\n  claude: {adapter: claude, max_sessions: two}\n", "ruleset:"},
		"string as list":    {"providers:\n  gen: {adapter: generic, max_sessions: 1, command: echo}\n", "ruleset:"},
	}
	for name, c := range cases {
		_, err := Parse([]byte(c.yaml))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err=%v want %q", name, err, c.want)
		}
	}
}

func TestOverlay(t *testing.T) {
	r, err := Parse([]byte("providers:\n  claude: {adapter: claude, max_sessions: 5}\nroutes:\n  implementer:\n    small: [deep]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Providers["claude"].MaxSessions != 5 || r.Providers["codex"].MaxSessions != 2 {
		t.Error("named map overlay")
	}
	if got := r.Routes["implementer"]["small"]; len(got) != 1 || got[0] != "deep" {
		t.Errorf("list not replaced: %v", got)
	}
	if got := r.Routes["implementer"]["normal"]; !slices.Equal(got, []string{"balanced", "codex"}) {
		t.Errorf("sibling lost: %v", got)
	}
}

func TestLoadMissing(t *testing.T) {
	if _, err := Load(filepath.Join(t.TempDir(), "none.yaml")); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "configs", "example.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Parse(b); err != nil {
		t.Fatalf("configs/example.yml invalid: %v", err)
	}
}

func sc(s, u, i, c int) task.Scores {
	return task.Scores{Scope: s, Uncertainty: u, Impact: i, Coordination: c}
}

func TestRouteGolden(t *testing.T) {
	r, _ := Defaults()
	f := false
	r2, _ := Parse([]byte("providers:\n  gemini: {adapter: gemini, enabled: false, max_sessions: 1}\n"))
	_ = f
	cases := []struct {
		name string
		rs   *Ruleset
		in   RouteInput
	}{
		{"small", r, RouteInput{Role: "implementer", Scores: sc(1, 0, 0, 0)}},
		{"normal", r, RouteInput{Role: "implementer", Scores: sc(2, 1, 1, 1)}},
		{"complex", r, RouteInput{Role: "implementer", Scores: sc(3, 3, 1, 0)}},
		{"impact override", r, RouteInput{Role: "implementer", Scores: sc(0, 0, 3, 0)}},
		{"low quota", r, RouteInput{Role: "implementer", Scores: sc(2, 1, 1, 0), Quota: map[string]int{"claude": 95}}},
		{"at cap", r, RouteInput{Role: "code-reviewer", Scores: sc(1, 0, 0, 0), Live: map[string]int{"codex": 2}}},
		{"known quota", r, RouteInput{Role: "code-reviewer", Scores: sc(1, 0, 0, 0), Quota: map[string]int{"codex": 48}}},
		{"disabled provider", r2, RouteInput{Role: "code-reviewer", Scores: sc(0, 0, 0, 0)}},
	}
	for _, c := range cases {
		ex, err := c.rs.Route(c.in)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		golden := filepath.Join(TESTDATA, strings.ReplaceAll(c.name, " ", "_")+".golden")
		got := ex.String()
		if *update {
			os.WriteFile(golden, []byte(got), 0o644)
		}
		want, err := os.ReadFile(golden)
		if err != nil || string(want) != got {
			t.Errorf("%s golden mismatch:\n%s\nwant:\n%s", c.name, got, want)
		}
		if again, _ := c.rs.Route(c.in); again.String() != got {
			t.Errorf("%s unstable", c.name)
		}
	}
	ex, _ := r.Route(RouteInput{Role: "implementer", Scores: sc(0, 0, 3, 0)})
	if ex.Band != "complex" || ex.Chosen != "deep" {
		t.Errorf("impact override: %+v", ex)
	}

	ex, _ = r.Route(RouteInput{Role: "code-reviewer", Scores: sc(1, 0, 0, 0), Live: map[string]int{"claude": 9}})
	if ex.Chosen != "codex_review" {
		t.Errorf("a full claude must spill to codex: %s", ex)
	}
	ex, _ = r.Route(RouteInput{Role: "code-reviewer", Scores: sc(1, 0, 0, 0), Live: map[string]int{"claude": 9, "codex": 9}})
	if ex.Chosen != "" || !strings.Contains(ex.String(), "queued") {
		t.Errorf("expected queued: %s", ex)
	}
	if _, err := r.Route(RouteInput{Role: "ghost"}); err == nil {
		t.Error("unknown role")
	}
}

func FuzzParse(f *testing.F) {
	f.Add([]byte("version: 1\n"))
	f.Add([]byte("providers: {a: {adapter: x, max_sessions: -1}}"))
	f.Add([]byte("routes: {r: {small: []}}\n"))
	f.Fuzz(func(t *testing.T, data []byte) {
		r, err := Parse(data)
		if err == nil {

			r.Route(RouteInput{Role: "implementer"})
			if first, again := r.Generation(), r.Generation(); first != again {
				t.Fatal("unstable generation")
			}
		}
	})
}

func TestKeysAreCaseInsensitiveAndDotsSurvive(t *testing.T) {
	r, err := Parse([]byte("models:\n  gpt-5.1: some-id\n"))
	if err != nil {
		t.Fatal(err)
	}
	if r.Models["gpt-5.1"] != "some-id" {
		t.Errorf("a key containing a dot was split: %v", r.Models)
	}
	if _, err := Parse([]byte("providers:\n  Claude: {adapter: claude, max_sessions: 1}\n")); err == nil || !strings.Contains(err.Error(), "must be lowercase") {
		t.Errorf("a mixed-case key must be rejected, not merged into the lowercase entry: %v", err)
	}
	if _, err := Parse([]byte("profiles:\n  x: {provider: Claude, model: m, effort: low, access: read_only}\n")); err == nil || !strings.Contains(err.Error(), "lowercase") {
		t.Errorf("a mixed-case reference must explain that keys are lowercase: %v", err)
	}
}

func TestEnvironmentNeverBecomesConfig(t *testing.T) {
	t.Setenv("ACP_TICKET", "T-1")
	t.Setenv("ACP_VERSION", "9")
	t.Setenv("ACP_PROVIDERS_CLAUDE_MAX_SESSIONS", "99")
	r, err := Parse(nil)
	if err != nil {
		t.Fatal(err)
	}
	if r.Version != 1 || r.Providers["claude"].MaxSessions == 99 {
		t.Fatal("worker environment leaked into the ruleset")
	}
}

func TestRetentionDays(t *testing.T) {
	r, err := Defaults()
	if err != nil || r.RetentionDays != 90 {
		t.Fatalf("default %d %v", r.RetentionDays, err)
	}
	if _, err := Parse([]byte("retention_days: -1\n")); err == nil {
		t.Fatal("negative retention accepted")
	}
	r, err = Parse([]byte("retention_days: 0\n"))
	if err != nil || r.RetentionDays != 0 {
		t.Fatalf("zero: %d %v", r.RetentionDays, err)
	}
}

func TestDefaultRoutesUseLaunchableProfiles(t *testing.T) {
	r, err := Defaults()
	if err != nil {
		t.Fatal(err)
	}
	for role, bands := range r.Routes {
		for band, list := range bands {
			for _, name := range list[:1] {
				p := r.Profiles[name]
				if p.ModelRef != "" || p.Model == "" {
					t.Errorf("routes.%s.%s profile %q needs an operator model_ref, not launchable by default", role, band, name)
				}
				if p.Provider != "claude" {
					t.Errorf("routes.%s.%s profile %q uses provider %q, want claude", role, band, name, p.Provider)
				}
			}
		}
	}
}

const TESTDATA = "../../testdata/internal/config"

func TestExampleGrokProvidersAreBoundedAndReadTheBriefFromAFile(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "configs", "example.yml"))
	if err != nil {
		t.Fatal(err)
	}
	r, err := Parse(b)
	if err != nil {
		t.Fatal(err)
	}
	for name, spec := range map[string]struct {
		model    string
		duration string
	}{"grok-impl": {"grok-4.7", "30m"}, "grok-write": {"grok-4.6", "20m"}, "grok-fast": {"grok-4.5", "15m"}} {
		p, ok := r.Providers[name]
		if !ok || p.Adapter != "generic" || p.MaxSessions < 1 {
			t.Fatalf("%s provider: %+v", name, p)
		}
		joined := strings.Join(p.Command, " ")
		for _, want := range []string{
			"command -v timeout",
			"gtimeout",
			spec.duration,
			`--prompt-file "$ACP_BRIEF_FILE"`,
			"--model " + spec.model,
			"--max-turns",
		} {
			if !strings.Contains(joined, want) {
				t.Errorf("%s lacks %q: %s", name, want, joined)
			}
		}
		if strings.Contains(joined, "--print") || strings.Contains(joined, "--always-approve") {
			t.Errorf("%s must not bypass permissions: %s", name, joined)
		}
		if pr := r.Profiles[name]; pr.Provider != name || pr.Model != spec.model {
			t.Errorf("profile %s: %+v", name, pr)
		}
	}
	if r.Profiles["grok-fast"].Access != "read_only" || !strings.Contains(strings.Join(r.Providers["grok-fast"].Command, " "), "--deny Write") {
		t.Error("grok-fast must be read only")
	}
}

func TestGrokTimeoutPickerWithNoTimeoutBinary(t *testing.T) {
	dir := t.TempDir()
	cmd := exec.Command("sh", "-c", `T=$(command -v timeout || command -v gtimeout); echo "${T:+$T 30m}"`)
	cmd.Env = append(os.Environ(), "PATH="+dir)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatal(err)
	}
	if strings.TrimSpace(string(out)) != "" {
		t.Fatalf("want empty output, got %q", out)
	}
}

func TestWeeklyCeilingBelongsToTheModelNotTheProvider(t *testing.T) {
	r, err := Parse([]byte(`providers:
  claude: {adapter: claude, max_sessions: 3, quota_ceiling_pct: 90}
profiles:
  big: {provider: claude, model: opus, effort: medium, access: scoped_write, weekly_ceiling_pct: 70}
  small: {provider: claude, model: haiku, effort: low, access: scoped_write}
routes:
  implementer: {small: [big, small], normal: [big, small], complex: [big, small]}
`))
	if err != nil {
		t.Fatal(err)
	}
	in := RouteInput{Role: "implementer", Scores: sc(2, 1, 1, 0), Quota: map[string]int{"claude": 74}}

	in.Weekly = map[string]int{"claude": 69}
	if ex, err := r.Route(in); err != nil || ex.Chosen != "big" {
		t.Fatalf("below the model's weekly ceiling: %+v %v", ex, err)
	}
	in.Weekly = map[string]int{"claude": 70}
	ex, err := r.Route(in)
	if err != nil || ex.Chosen != "small" {
		t.Fatalf("at the ceiling the route must fall back to the next model: %+v %v", ex, err)
	}
	if got := ex.Candidates[0].Skip; !strings.Contains(got, "weekly quota 70% at or above ceiling 70%") {
		t.Errorf("skip reason %q", got)
	}
	in.Weekly = nil
	if ex, err := r.Route(in); err != nil || ex.Chosen != "big" {
		t.Fatalf("unknown weekly reading must not skip: %+v %v", ex, err)
	}
}

func TestSonnetWeekHoldsOnlySonnetProfiles(t *testing.T) {
	r, err := Parse([]byte(`providers:
  claude: {adapter: claude, max_sessions: 3, quota_ceiling_pct: 90}
models: {fast: claude-sonnet-x}
profiles:
  named: {provider: claude, model: sonnet, effort: medium, access: scoped_write, weekly_ceiling_pct: 70}
  referred: {provider: claude, model_ref: fast, effort: medium, access: scoped_write}
  other: {provider: claude, model: opus, effort: medium, access: scoped_write, weekly_ceiling_pct: 70}
routes:
  implementer: {small: [named, referred, other], normal: [named, referred, other], complex: [named, referred, other]}
`))
	if err != nil {
		t.Fatal(err)
	}
	in := RouteInput{Role: "implementer", Scores: sc(2, 1, 1, 0), Quota: map[string]int{"claude": 10}, Weekly: map[string]int{"claude": 10}}
	for _, tc := range []struct {
		sonnet int
		chosen string
	}{{69, "named"}, {70, "referred"}, {90, "other"}} {
		in.Sonnet = map[string]int{"claude": tc.sonnet}
		if ex, err := r.Route(in); err != nil || ex.Chosen != tc.chosen {
			t.Errorf("sonnet week %d%%: chose %q, want %q (%v)", tc.sonnet, ex.Chosen, tc.chosen, err)
		}
	}
	ex, err := r.Route(in)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"Sonnet week 90% at or above ceiling 70%", "Sonnet week 90% at or above ceiling 90%"} {
		if got := ex.Candidates[i].Skip; got != want {
			t.Errorf("skip reason %q, want %q", got, want)
		}
	}
}

func TestWeeklyCeilingMustBeAPercent(t *testing.T) {
	_, err := Parse([]byte("profiles:\n  deep: {provider: claude, model: opus, effort: medium, access: scoped_write, weekly_ceiling_pct: 101}\n"))
	if err == nil || !strings.Contains(err.Error(), "profiles.deep.weekly_ceiling_pct") {
		t.Fatalf("want a profiles.deep.weekly_ceiling_pct error, got %v", err)
	}
}

func TestQuotaSourceMustBeKnown(t *testing.T) {
	ok := "providers:\n  grok-impl: {adapter: generic, max_sessions: 1, quota_source: grok, command: [sh, -c, exit 0]}\n"
	if r, err := Parse([]byte(ok)); err != nil || r.Providers["grok-impl"].QuotaSource != "grok" {
		t.Fatalf("quota_source grok must parse: %v", err)
	}
	bad := "providers:\n  x: {adapter: generic, max_sessions: 1, quota_source: bogus, command: [sh]}\n"
	if _, err := Parse([]byte(bad)); err == nil || !strings.Contains(err.Error(), "providers.x.quota_source") {
		t.Fatalf("want a providers.x.quota_source error, got %v", err)
	}
}

func TestUnknownAdapterIsRejected(t *testing.T) {
	_, err := Parse([]byte("providers:\n  x: {adapter: nope, max_sessions: 1}\n"))
	if err == nil || !strings.Contains(err.Error(), "providers.x.adapter") {
		t.Fatalf("%v", err)
	}
}
