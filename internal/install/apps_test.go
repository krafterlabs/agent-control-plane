package install

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestAppsReportsWhatIsInjectedPerHost(t *testing.T) {
	l := Layout{Home: t.TempDir(), StateDir: t.TempDir()}
	roles := []Role{{Name: "reviewer"}, {Name: "writer"}}
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(l.Home, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".claude/agents/acp-reviewer.md", "x")
	write(".claude/agents/acp-writer.md", "x")
	write(".claude/skills/acp-driver/SKILL.md", "x")
	write(".claude/settings.json", `{"hooks":{"Stop":[{"hooks":[{"command":"\"$HOME/.local/bin/acp\" hook claude turn-end"}]}]}}`)
	write(".codex/agents/acp-reviewer.toml", "x")
	write(".codex/hooks.json", `{"hooks":{}}`)
	want := []AppInfo{
		{Name: "claude", Roles: "2/2", Skills: "yes", Hooks: "yes"},
		{Name: "gemini", Roles: "0/2", Skills: "no", Hooks: "not supported"},
		{Name: "cursor", Roles: "0/2", Skills: "no", Hooks: "no"},
		{Name: "codex", Roles: "1/2", Skills: "no", Hooks: "no"},
	}
	if got := l.Apps(roles); !reflect.DeepEqual(got, want) {
		t.Fatalf("got\n%+v\nwant\n%+v", got, want)
	}
}

func TestAppsClaudeSkillsYesWhenAgentsPresentWithoutEmbeddedSkill(t *testing.T) {
	l := Layout{Home: t.TempDir(), StateDir: t.TempDir()}
	roles := []Role{{Name: "reviewer"}, {Name: "writer"}}
	write := func(rel, body string) {
		t.Helper()
		p := filepath.Join(l.Home, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(".claude/agents/acp-reviewer.md", "x")
	write(".claude/agents/acp-writer.md", "x")
	got := l.Apps(roles)
	if got[0].Name != "claude" || got[0].Skills != "yes" {
		t.Fatalf("claude %+v", got[0])
	}
}
