package install

import (
	"strings"
	"testing"
)

func relSet(items []Item) map[string]bool {
	out := map[string]bool{}
	for _, it := range items {
		out[it.Rel] = true
	}
	return out
}

func TestClaudeGetsTheACPBandPlugin(t *testing.T) {
	got := relSet(items(t, "bin"))
	for _, want := range []string{
		".claude/skills/acp-band/.claude-plugin/plugin.json",
		".claude/skills/acp-band/hooks/hooks.json",
		".claude/skills/acp-band/hooks/register.tsx",
		".claude/skills/acp-band/types/index.d.ts",
	} {
		if !got[want] {
			t.Errorf("missing %s", want)
		}
	}
}

func TestOtherHostsGetNoPlugin(t *testing.T) {
	for rel := range relSet(items(t, "bin")) {
		if strings.Contains(rel, "acp-band") && !strings.HasPrefix(rel, ".claude/skills/acp-band/") {
			t.Errorf("plugin leaked to %s", rel)
		}
	}
}

func TestPluginTestsAreNotInstalledAndPluginIsNotStampedOrMerged(t *testing.T) {
	it, err := DesiredWithVersion([]byte("bin"), "9.9.9")
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range it {
		if !strings.HasPrefix(i.Rel, ".claude/skills/acp-band/") {
			continue
		}
		if strings.Contains(i.Rel, ".test.") {
			t.Errorf("test file installed: %s", i.Rel)
		}
		if i.IsHooks {
			t.Errorf("plugin hooks.json must be a plain file: %s", i.Rel)
		}
		if strings.Contains(string(i.Content), "acp_version") {
			t.Errorf("plugin file stamped: %s", i.Rel)
		}
	}
}
