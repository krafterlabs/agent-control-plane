package install

import (
	"encoding/json"
	"maps"
	"os"
	"strings"
	"testing"

	"github.com/pelletier/go-toml/v2"
)

func TestAgentFormatsPerHost(t *testing.T) {
	rs, _ := Roles()
	var reviewer, implementer Role
	for _, r := range rs {
		switch r.Name {
		case "code-reviewer":
			reviewer = r
		case "implementer":
			implementer = r
		}
	}
	gem := string(renderGemini(reviewer))
	if !strings.Contains(gem, "tools:\n  - read_file\n") || strings.Contains(gem, "write_file") {
		t.Errorf("gemini reviewer:\n%s", gem)
	}
	if cur := string(renderCursor(reviewer)); !strings.Contains(cur, "readonly: true") || !strings.Contains(cur, "model: inherit") {
		t.Errorf("cursor reviewer:\n%s", cur)
	}
	if cur := string(renderCursor(implementer)); !strings.Contains(cur, "readonly: false") {
		t.Errorf("cursor implementer:\n%s", cur)
	}
	for _, r := range []Role{reviewer, implementer, {Name: "tricky", Description: `has "quotes" and \ slash`, Body: "line one\n\"\"\"triple\"\"\" and \\ and 'single'\n"}} {
		var doc struct {
			Name, Description string
			Developer         string `toml:"developer_instructions"`
		}
		if err := toml.Unmarshal(renderCodex(r), &doc); err != nil {
			t.Fatalf("codex %s is not valid TOML: %v\n%s", r.Name, err, renderCodex(r))
		}
		if doc.Name != "acp-"+r.Name || doc.Description != r.Description || !strings.Contains(doc.Developer, strings.TrimSpace(r.Body)) {
			t.Errorf("codex %s round trip: %+v", r.Name, doc)
		}
	}
	if !strings.Contains(string(renderCodex(reviewer)), "read-only") {
		t.Error("codex cannot enforce read-only, so the instructions must say it")
	}
}

func TestToolsAreRenderedPerHost(t *testing.T) {
	cases := []struct {
		name           string
		role           Role
		claude, gemini string
	}{
		{"default write", Role{Name: "a"}, "tools: Read, Grep, Glob, Edit, Write, Bash\n",
			"tools:\n  - read_file\n  - grep_search\n  - glob\n  - replace\n  - write_file\n  - run_shell_command\n---"},
		{"default read", Role{Name: "a", ReadOnly: true}, "tools: Read, Grep, Glob, Bash\n",
			"tools:\n  - read_file\n  - grep_search\n  - glob\n  - run_shell_command(acp)\n---"},
		{"listed", Role{Name: "a", Tools: []string{"Read", "Bash", "WebFetch", "WebSearch"}}, "tools: Read, Bash, WebFetch, WebSearch\n",
			"tools:\n  - read_file\n  - run_shell_command\n  - web_fetch\n  - google_web_search\n---"},
		{"listed read", Role{Name: "a", ReadOnly: true, Tools: []string{"Grep", "Bash"}}, "tools: Grep, Bash\n",
			"tools:\n  - grep_search\n  - run_shell_command(acp)\n---"},
	}
	for _, c := range cases {
		if got := string(renderClaude(c.role)); !strings.Contains(got, c.claude) {
			t.Errorf("claude %s:\n%s", c.name, got)
		}
		if got := string(renderGemini(c.role)); !strings.Contains(got, c.gemini) {
			t.Errorf("gemini %s:\n%s", c.name, got)
		}
	}
}

func TestSkillsAreInstalledOncePerDirectory(t *testing.T) {
	count := map[string]int{}
	for _, it := range items(t, "bin") {
		if strings.HasSuffix(it.Rel, "/SKILL.md") {
			count[it.Rel]++
		}
	}
	want := map[string]int{
		".claude/skills/acp-orchestrator/SKILL.md": 1, ".claude/skills/acp-worker/SKILL.md": 1,
		".agents/skills/acp-orchestrator/SKILL.md": 1, ".agents/skills/acp-worker/SKILL.md": 1,
	}
	if !maps.Equal(count, want) {
		t.Fatalf("skill copies: %v", count)
	}
}

func TestStaleDriverSkillIsRemoved(t *testing.T) {
	l := scratch(t)
	old := items(t, "bin")
	for i := range old {
		old[i].Rel = strings.Replace(old[i].Rel, "skills/acp-worker/", "skills/acp-driver/", 1)
	}
	if _, err := l.Apply(old, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{".claude/skills/acp-driver", ".agents/skills/acp-driver"} {
		if _, err := os.Stat(l.abs(dir)); err == nil {
			t.Errorf("%s left behind", dir)
		}
	}
	for _, p := range []string{".claude/skills/acp-worker/references/report.md", ".agents/skills/acp-orchestrator/SKILL.md"} {
		if _, err := os.Stat(l.abs(p)); err != nil {
			t.Errorf("%s missing", p)
		}
	}
}

func TestHooksForEveryHostMergeAndRollBack(t *testing.T) {
	l := scratch(t)
	cursorForeign := `{"version": 1, "hooks": {"afterFileEdit": [{"command": "./format.sh"}]}}`
	codexForeign := `{"hooks": {"Stop": [{"hooks": [{"type": "command", "command": "echo mine"}]}]}}`
	os.MkdirAll(l.abs(".cursor"), 0o755)
	os.MkdirAll(l.abs(".codex"), 0o755)
	os.WriteFile(l.abs(".cursor/hooks.json"), []byte(cursorForeign), 0o600)
	os.WriteFile(l.abs(".codex/hooks.json"), []byte(codexForeign), 0o600)
	for i := 0; i < 2; i++ {
		if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
			t.Fatal(err)
		}
	}
	read := func(rel string) map[string]any {
		var m map[string]any
		b, _ := os.ReadFile(l.abs(rel))
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatalf("%s: %v\n%s", rel, err, b)
		}
		return m
	}
	cur := read(".cursor/hooks.json")
	if cur["version"] != float64(1) {
		t.Errorf("cursor version lost: %v", cur["version"])
	}
	hooks := cur["hooks"].(map[string]any)
	for _, ev := range []string{"afterFileEdit", "subagentStart", "subagentStop"} {
		if n := len(hooks[ev].([]any)); n != 1 {
			t.Errorf("cursor %s has %d entries", ev, n)
		}
	}
	if c := hooks["subagentStart"].([]any)[0].(map[string]any)["command"]; c != `"$HOME/.local/bin/acp" hook cursor subagent-start` {
		t.Errorf("cursor command %v", c)
	}
	cx := read(".codex/hooks.json")["hooks"].(map[string]any)
	if len(cx["SubagentStart"].([]any)) != 1 || len(cx["Stop"].([]any)) != 1 {
		t.Errorf("codex hooks: %v", cx)
	}
	if _, err := l.Rollback(nil, false); err != nil {
		t.Fatal(err)
	}
	for rel, foreign := range map[string]string{".cursor/hooks.json": cursorForeign, ".codex/hooks.json": codexForeign} {
		var want, got any
		json.Unmarshal([]byte(foreign), &want)
		b, _ := os.ReadFile(l.abs(rel))
		json.Unmarshal(b, &got)
		if !jsonEqual(want, got) {
			t.Errorf("%s not restored:\n%s", rel, b)
		}
	}
}

func TestFreshHooksFilesAreRemovedOnRollback(t *testing.T) {
	l := scratch(t)
	if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Rollback(nil, false); err != nil {
		t.Fatal(err)
	}
	for _, rel := range []string{".cursor/hooks.json", ".codex/hooks.json", ".claude/settings.json", ".cursor/agents", ".codex/agents", ".agents"} {
		if _, err := os.Stat(l.abs(rel)); err == nil {
			t.Errorf("%s left behind", rel)
		}
	}
}

func TestGeminiSkillsMoveToSharedDirectory(t *testing.T) {
	l := scratch(t)
	old := items(t, "bin")
	for i := range old {
		if strings.HasPrefix(old[i].Rel, ".agents/skills/") {
			old[i].Rel = ".gemini/skills/" + strings.TrimPrefix(old[i].Rel, ".agents/skills/")
		}
	}
	if _, err := l.Apply(old, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(l.abs(".gemini/skills/acp-worker/SKILL.md")); err == nil {
		t.Error("old gemini skill copy not removed")
	}
	if _, err := os.Stat(l.abs(".agents/skills/acp-worker/SKILL.md")); err != nil {
		t.Error("shared skill missing")
	}
}

func jsonEqual(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}

func TestSkillsTellAgentsHowToDiscoverCommands(t *testing.T) {
	for _, it := range items(t, "bin") {
		if !strings.HasSuffix(it.Rel, "/SKILL.md") {
			continue
		}
		for _, want := range []string{"`acp help --json`", "flags", "Pass `--json`", "3 | queued"} {
			if !strings.Contains(string(it.Content), want) {
				t.Errorf("%s lacks %q", it.Rel, want)
			}
		}
	}
}

func TestCodexRulesAllowOnlyTheWorkerCommands(t *testing.T) {
	items, err := DesiredWithVersionOpts(nil, "1.0.0", DesiredOpts{})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		if it.Rel == ".codex/rules/acp.rules" {
			want := "prefix_rule(pattern = [\"acp\", [\"role\", \"report\", \"status\", \"help\", \"doctor\"]], decision = \"allow\")\n"
			if string(it.Content) != want {
				t.Errorf("got %q", it.Content)
			}
			return
		}
	}
	t.Fatal("setup installs no codex rules")
}
