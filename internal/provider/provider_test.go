package provider

import (
	"context"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"acp/internal/config"
	"acp/internal/task"
)

func rules(t *testing.T, y string) *config.Ruleset {
	t.Helper()
	r, err := config.Parse([]byte(y))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

const bp = "/b"

func ticket(prov, prof string) task.Ticket {
	return task.Ticket{ID: "T1", Provider: prov, Profile: prof, Brief: task.Brief{Role: "implementer", Text: "fix it"}}
}

func TestClaudeArgv(t *testing.T) {
	r := rules(t, "")
	got := Argv(r, bp)(ticket("claude", "balanced"))
	want := []string{"claude", "--model", "sonnet", "--effort", "medium", "--allowedTools", "Bash(acp role *)", "Bash(acp report *)", "Bash(acp status)", "Bash(acp status *)", "Bash(acp help *)", "Bash(acp doctor)", "Bash(acp doctor *)", "Read(//b/T1.md)", "--permission-mode", "acceptEdits", "--append-system-prompt", Primer(ticket("claude", "balanced")), "--", BriefPrompt("/b/T1.md")}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %q", got)
	}
	y := "profiles:\n  ro: {provider: claude, model: m, access: read_only}\n"
	ro := Argv(rules(t, y), bp)(ticket("claude", "ro"))
	want = []string{"claude", "--model", "m", "--allowedTools", "Bash(acp role *)", "Bash(acp report *)", "Bash(acp status)", "Bash(acp status *)", "Bash(acp help *)", "Bash(acp doctor)", "Bash(acp doctor *)", "Read(//b/T1.md)", "--disallowedTools", "Edit", "Write", "NotebookEdit", "--permission-mode", "default", "--append-system-prompt", Primer(ticket("claude", "ro")), "--", BriefPrompt("/b/T1.md")}
	if !reflect.DeepEqual(ro, want) {
		t.Errorf("read_only: got %q", ro)
	}
}

func TestGeminiArgvAndEffortRejected(t *testing.T) {
	y := `providers:
  gemini: {adapter: gemini, enabled: true, max_sessions: 1}
profiles:
  g: {provider: gemini, model: some-model, access: scoped_write}
`
	r := rules(t, y)
	got := Argv(r, bp)(ticket("gemini", "g"))
	if got == nil || got[0] != "gemini" || got[1] != "--model" || got[2] != "some-model" || got[4] != "auto_edit" {
		t.Fatalf("%q", got)
	}
	if !strings.Contains(got[6], "/b/T1.md") || strings.Contains(strings.Join(got, " "), "fix it") {
		t.Errorf("gemini must point at the brief file, not carry the text: %q", got)
	}
}

func TestModelRefResolutionAndUnresolved(t *testing.T) {
	y := "profiles:\n  deep: {provider: claude, model: \"\", model_ref: strong, effort: medium, access: scoped_write}\n"
	if got := Argv(rules(t, y), bp)(ticket("claude", "deep")); got != nil {
		t.Fatalf("unresolved model_ref launched: %q", got)
	}
	got := Argv(rules(t, y+"models: {strong: claude-x}\n"), bp)(ticket("claude", "deep"))
	if got == nil || got[2] != "claude-x" {
		t.Fatalf("%q", got)
	}
}

func TestConfiguredCommandWinsAndUnknownAdapterNil(t *testing.T) {
	r := rules(t, "providers:\n  custom: {adapter: generic, max_sessions: 1, command: [mytool, --x]}\nprofiles:\n  c: {provider: custom, model: m, access: scoped_write}\n  review: {provider: codex, model: m, access: read_only}\n")
	if got := Argv(r, bp)(ticket("custom", "c")); !reflect.DeepEqual(got, []string{"mytool", "--x"}) {
		t.Fatalf("%q", got)
	}
	if got := Argv(r, bp)(ticket("codex", "review")); got != nil {
		t.Fatalf("codex has no builder yet: %q", got)
	}
}

func TestCanaryDetectsMissingFlags(t *testing.T) {
	run := func(_ context.Context, name string, args ...string) (string, error) {
		switch {
		case args[0] == "--version":
			return "9.9.9 (Fake)\n", nil
		}
		return "  --model  --permission-mode  --append-system-prompt  --allowedTools  --disallowedTools", nil
	}
	res, ok := Canary(context.Background(), "claude", run)
	if !ok || !res.Installed || res.Version != "9.9.9 (Fake)" || !reflect.DeepEqual(res.Missing, []string{"--effort"}) || res.OK() {
		t.Fatalf("%+v", res)
	}
	if _, ok := Canary(context.Background(), "codex", run); ok {
		t.Error("no canary for codex")
	}
	none := func(context.Context, string, ...string) (string, error) { return "", exec.ErrNotFound }
	if r, _ := Canary(context.Background(), "claude", none); r.Installed || !r.OK() {
		t.Errorf("absent CLI must be optional: %+v", r)
	}
}

func TestRealClaudeCanary(t *testing.T) {
	res, _ := Canary(context.Background(), "claude", ExecRunner)
	if !res.Installed {
		t.Skip("claude not installed")
	}
	if !res.OK() {
		t.Fatalf("installed claude %s lacks %v", res.Version, res.Missing)
	}
}

func TestLaunchableMatchesDefaultRuleset(t *testing.T) {
	r := rules(t, "profiles:\n  review: {provider: codex, model: \"\", model_ref: operator_review_model, effort: medium, access: read_only}\n")
	l := Launchable(r)
	if got := l("balanced"); got != "" {
		t.Errorf("claude profile should launch: %q", got)
	}
	got := l("review")
	if !strings.Contains(got, "operator_review_model") {
		t.Errorf("unresolved model_ref must be reported: %q", got)
	}
	r2 := rules(t, "profiles:\n  review: {provider: codex, model: \"\", model_ref: operator_review_model, effort: medium, access: read_only}\nmodels: {operator_review_model: some-model}\n")
	if got := Launchable(r2)("review"); !strings.Contains(got, `adapter "codex" has no launcher`) {
		t.Errorf("codex has no launcher yet: %q", got)
	}
	r3 := rules(t, "providers:\n  codex: {adapter: codex, max_sessions: 2, command: [codex]}\nprofiles:\n  review: {provider: codex, model: \"\", model_ref: operator_review_model, effort: medium, access: read_only}\n")
	if got := Launchable(r3)("review"); got != "" {
		t.Errorf("configured command makes it launchable: %q", got)
	}
}

func TestBriefTextNeverReachesArgv(t *testing.T) {
	tk := ticket("claude", "balanced")
	tk.Brief.Text = "--dangerously-skip-permissions rm everything"
	got := Argv(rules(t, ""), bp)(tk)
	if strings.Contains(strings.Join(got, "\x00"), "dangerously") {
		t.Fatalf("brief text is in argv: %q", got)
	}
	n := len(got)
	if got[n-2] != "--" || got[n-1] != BriefPrompt("/b/T1.md") {
		t.Fatalf("prompt must be the fixed pointer after --: %q", got[n-3:])
	}
}

func TestArgvFollowsTheTicketsProfile(t *testing.T) {
	tk := ticket("gemini", "balanced")
	got := Argv(rules(t, ""), bp)(tk)
	if got == nil || got[0] != "claude" {
		t.Fatalf("the profile decides the provider, not the ticket's provider field: %q", got)
	}
}

func TestForeignNames(t *testing.T) {
	rules, err := config.Parse([]byte("providers:\n  mine: {adapter: generic, max_sessions: 1, command: [sh, -c, x]}\n"))
	if err != nil {
		t.Fatal(err)
	}
	got := ForeignNames(rules)
	if len(got["claude"]) != 1 || got["claude"][0] != "claude" || len(got["codex"]) != 1 {
		t.Fatalf("names %v", got)
	}
	if _, ok := got["mine"]; ok {
		t.Fatalf("a generic command such as sh must not be matched by name: %v", got)
	}
}

func TestPrimerKeepsAWorkerOffApprovalPrompts(t *testing.T) {
	p := Primer(ticket("claude", "balanced"))
	for _, want := range []string{"the acp-worker skill", "acp role worker", "one command per call", "no `;`, `&&` or `|`", "do not read environment variables", "may stop for a human to approve"} {
		if !strings.Contains(p, want) {
			t.Errorf("primer lacks %q:\n%s", want, p)
		}
	}
}
