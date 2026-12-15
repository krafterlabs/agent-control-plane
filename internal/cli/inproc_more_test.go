package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestQuotaCommands(t *testing.T) {
	h := newHarness(t)
	tests := []struct {
		name string
		args []string
		code int
		err  string
	}{
		{"unknown subcommand", []string{"quota", "bogus"}, ExitUsage, "usage: acp quota"},
		{"extra status arg", []string{"quota", "status", "extra"}, ExitUsage, "usage: acp quota"},
		{"status rejects pool", []string{"quota", "status", "--pool", "weekly"}, ExitUsage, "not defined"},
		{"bare rejects pool", []string{"quota", "--pool", "weekly"}, ExitUsage, "not defined"},
		{"record rejects json", []string{"quota", "record", "custom", "10", "--json"}, ExitUsage, "not defined"},
		{"unknown provider", []string{"quota", "record", "nope", "10"}, ExitError, "unknown provider"},
		{"bad percent", []string{"quota", "record", "custom", "101"}, ExitUsage, "PERCENT"},
		{"missing args", []string{"quota", "record", "custom"}, ExitUsage, "usage"},
		{"ttl and resets", []string{"quota", "record", "custom", "5", "--ttl", "1h", "--resets", "2999-01-01"}, ExitUsage, "not both"},
		{"bad resets", []string{"quota", "record", "custom", "5", "--resets", "soon"}, ExitUsage, "--resets"},
		{"past resets", []string{"quota", "record", "custom", "5", "--resets", "2000-01-01"}, ExitUsage, "past"},
		{"ttl not positive", []string{"quota", "record", "custom", "5", "--ttl", "0s"}, ExitUsage, "positive"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, _, errs := h.run(tc.args...)
			if code != tc.code || !strings.Contains(errs, tc.err) {
				t.Fatalf("%d %q", code, errs)
			}
		})
	}
	code, out, _ := h.run("quota")
	if code != ExitOK || !strings.Contains(out, "Unknown") {
		t.Fatalf("empty bare quota %d %q", code, out)
	}
	code, out, _ = h.run("quota", "--json")
	if code != ExitOK || strings.TrimSpace(out) != "[]" {
		t.Fatalf("empty bare quota json %d %q", code, out)
	}
	code, out, _ = h.run("quota", "status")
	if code != ExitOK || !strings.Contains(out, "Unknown") {
		t.Fatalf("empty status %d %q", code, out)
	}
	if code, out, errs := h.run("quota", "record", "custom", "42", "--pool", "weekly"); code != ExitOK || !strings.Contains(out, "recorded custom weekly 42%") {
		t.Fatalf("record %d %q %q", code, out, errs)
	}
	code, out, _ = h.run("quota")
	if code != ExitOK || !strings.Contains(out, "42%") || strings.Contains(out, "\x1b") {
		t.Fatalf("bare quota %d %q", code, out)
	}
	code, out, _ = h.run("quota", "status")
	if code != ExitOK || !strings.Contains(out, "42%") || strings.Contains(out, "\x1b") {
		t.Fatalf("status %d %q", code, out)
	}
	for _, args := range [][]string{{"quota", "--json"}, {"quota", "status", "--json"}} {
		_, out, _ = h.run(args...)
		var rows []map[string]any
		if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) != 1 || rows[0]["percent"].(float64) != 42 {
			t.Fatalf("%v json %q %v", args, out, err)
		}
	}
}

func TestHookCommand(t *testing.T) {
	h := newHarness(t)
	run := func(payload string, args ...string) (int, string) {
		var out, errb strings.Builder
		io := IO{Out: &out, Err: &errb, In: strings.NewReader(payload), Pid: h.pid, Proc: h.proc,
			Getenv: func(k string) string { return h.env[k] }}
		return Run(append([]string{"hook"}, args...), io), errb.String()
	}
	tests := []struct {
		name    string
		payload string
		args    []string
		code    int
		err     string
	}{
		{"wrong arity", "", []string{"claude"}, ExitUsage, "usage: acp hook"},
		{"unknown event", "", []string{"claude", "boom"}, ExitUsage, "unknown hook event"},
		{"bad json is soft", "{", []string{"claude", "subagent-start"}, ExitOK, "unreadable payload"},
		{"missing identity is soft", `{"session_id":"s"}`, []string{"claude", "subagent-start"}, ExitOK, "stable identity"},
		{"no ledger is ignored", `{"session_id":"s","agent_id":"a"}`, []string{"claude", "subagent-start"}, ExitOK, ""},
		{"advisor needs no agent", `{"session_id":"s"}`, []string{"claude", "advisor"}, ExitOK, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			code, errs := run(tc.payload, tc.args...)
			if code != tc.code || !strings.Contains(errs, tc.err) {
				t.Fatalf("%d %q", code, errs)
			}
		})
	}
	h.run("role", "driver")
	if code, errs := run(`{"session_id":"s","agent_id":"a","event_id":"e1"}`, "claude", "subagent-start"); code != ExitOK || errs != "" {
		t.Fatalf("record %d %q", code, errs)
	}
	_, out, _ := h.run("state", "--json")
	var st struct {
		Native any `json:"native"`
	}
	if err := json.Unmarshal([]byte(out), &st); err != nil || st.Native == nil {
		t.Fatalf("state native %q %v", out, err)
	}
}

func TestTickDoctorAndRework(t *testing.T) {
	h := newHarness(t)
	if code, out, _ := h.run("tick"); code != ExitOK || out != "" {
		t.Fatalf("tick without ledger %d %q", code, out)
	}
	code, out, _ := h.run("doctor", "--json")
	var d struct {
		Checks []check `json:"checks"`
	}
	if err := json.Unmarshal([]byte(out), &d); err != nil || len(d.Checks) == 0 {
		t.Fatalf("doctor %d %q %v", code, out, err)
	}
	if d.Checks[0].Name != "ruleset" || !d.Checks[0].OK {
		t.Fatalf("ruleset check %+v", d.Checks[0])
	}
	if _, out, _ := h.run("doctor"); !strings.Contains(out, "ruleset") || !strings.Contains(out, "acp version") || !strings.Contains(out, "host setup") || strings.Contains(out, "\x1b") {
		t.Fatalf("doctor text %q", out)
	}

	h.env["ACP_HOME"] = filepath.Join(h.home, "missing")
	h.run("doctor")
	h.env["ACP_HOME"] = h.home

	if code, _, errs := h.run("rework"); code != ExitUsage {
		t.Fatalf("rework no ticket %d %q", code, errs)
	}
	h.run("role", "driver")
	if code, _, errs := h.run("rework", "T1"); code != ExitError || !strings.Contains(errs, "orchestrator") {
		t.Fatalf("driver rework %d %q", code, errs)
	}
	h.run("role", "orchestrator")
	if code, _, errs := h.run("launch", "implementer", "--text", "x"); code == ExitError {
		t.Fatalf("launch %q", errs)
	}
	if code, _, _ := h.run("tick"); code != ExitOK {
		t.Fatalf("tick %d", code)
	}
}

func TestInvalidRulesetReportedByDoctor(t *testing.T) {
	h := newHarness(t)
	writeConfig(t, h.home, "version: 1\nbogus: true\n")
	code, out, _ := h.run("doctor", "--json")
	if code != ExitError || !strings.Contains(out, `"ok": false`) {
		t.Fatalf("%d %q", code, out)
	}
}

func TestTmuxVersion(t *testing.T) {
	tests := []struct {
		in         string
		major, min int
		ok         bool
	}{
		{"tmux 3.4", 3, 4, true},
		{"tmux next-3.5\n", 3, 5, true},
		{"tmux 3.3a", 3, 3, true},
		{"garbage", 0, 0, false},
	}
	for _, tc := range tests {
		a, b, ok := tmuxVersion(tc.in)
		if a != tc.major || b != tc.min || ok != tc.ok {
			t.Errorf("%q: %d.%d %v", tc.in, a, b, ok)
		}
	}
}

func TestSetupModes(t *testing.T) {
	h := newHarness(t)
	scratch := t.TempDir()
	if code, _, errs := h.run("setup"); code != ExitUsage || !strings.Contains(errs, "exactly one") {
		t.Fatalf("%d %q", code, errs)
	}
	if code, _, _ := h.run("setup", "--plan", "--apply"); code != ExitUsage {
		t.Fatalf("both modes %d", code)
	}
	if code, out, errs := h.run("setup", "--plan", "--home", scratch); code != ExitOK || out == "" {
		t.Fatalf("plan %d %q %q", code, out, errs)
	}
}

func TestSetupPlanInstallsOperatorRoles(t *testing.T) {
	h := newHarness(t)
	rolesDir := filepath.Join(h.home, "config", "roles")
	os.MkdirAll(rolesDir, 0o755)
	os.WriteFile(filepath.Join(rolesDir, "security.md"), []byte("---\nname: security\ndescription: Audits for vulnerabilities.\naccess: read\n---\nYou audit."), 0o644)
	scratch := t.TempDir()
	code, out, errs := h.run("setup", "--plan", "--home", scratch)
	if code != ExitOK || !strings.Contains(out, ".claude/agents/acp-security.md") || !strings.Contains(out, ".gemini/agents/acp-security.md") {
		t.Fatalf("code %d out %q err %q", code, out, errs)
	}
	os.WriteFile(filepath.Join(rolesDir, "bad.md"), []byte("not a role"), 0o644)
	if code, _, errs := h.run("setup", "--plan", "--home", scratch); code == ExitOK || !strings.Contains(errs, "bad.md") {
		t.Fatalf("bad role accepted: %d %q", code, errs)
	}
	if code, out, _ := h.run("doctor"); !strings.Contains(out, "FAIL custom roles") {
		t.Fatalf("doctor out %q (code %d)", out, code)
	}
}

func TestHookAcceptsCursorAndCodexPayloads(t *testing.T) {
	h := newHarness(t)
	h.run("role", "driver")
	run := func(payload string, args ...string) string {
		var out, errb strings.Builder
		io := IO{Out: &out, Err: &errb, In: strings.NewReader(payload), Pid: h.pid, Proc: h.proc,
			Getenv: func(k string) string { return h.env[k] }}
		if code := Run(append([]string{"hook"}, args...), io); code != ExitOK {
			t.Fatalf("exit %d", code)
		}
		return errb.String()
	}
	cursor := `{"conversation_id":"c1","generation_id":"g1","subagent_id":"sub1","subagent_type":"x","user_email":"a@b.c"}`
	if errs := run(cursor, "cursor", "subagent-start"); errs != "" {
		t.Errorf("cursor payload rejected: %q", errs)
	}
	codex := `{"session_id":"s1","turn_id":"t","agent_id":"ag1","agent_type":"x"}`
	if errs := run(codex, "codex", "subagent-stop"); errs != "" {
		t.Errorf("codex payload rejected: %q", errs)
	}
	code, out, _ := h.run("state", "--json")
	if code != ExitOK || strings.Contains(out, "a@b.c") {
		t.Errorf("state %d must not hold the cursor user email: %s", code, out)
	}
}

func FuzzHookPayload(f *testing.F) {
	for _, s := range []string{"", "{", `{"session_id":"s","agent_id":"a"}`, `{"conversation_id":"c","subagent_id":"x"}`, `[]`, `{"session_id":1}`, "\x00\xff"} {
		f.Add(s)
	}
	h := newHarness(f)
	f.Fuzz(func(t *testing.T, payload string) {
		for _, ev := range []string{"subagent-start", "subagent-stop", "advisor"} {
			var out, errb strings.Builder
			io := IO{Out: &out, Err: &errb, In: strings.NewReader(payload), Pid: h.pid, Proc: h.proc,
				Getenv: func(k string) string { return h.env[k] }}
			if code := Run([]string{"hook", "claude", ev}, io); code != ExitOK {
				t.Fatalf("hook exited %d for %q", code, payload)
			}
		}
	})
}
