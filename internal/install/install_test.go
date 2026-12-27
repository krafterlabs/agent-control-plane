package install

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func scratch(t *testing.T) Layout {
	t.Helper()
	h := t.TempDir()
	return Layout{Home: h, StateDir: filepath.Join(h, ".local", "state", "acp", "install")}
}

func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	out := map[string]string{}
	filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := os.ReadFile(p)
			rel, _ := filepath.Rel(dir, p)
			out[rel] = string(b)
		}
		return nil
	})
	return out
}

func items(t *testing.T, bin string) []Item {
	t.Helper()
	it, err := DesiredWithVersionOpts([]byte(bin), "", DesiredOpts{})
	if err != nil {
		t.Fatal(err)
	}
	return it
}

const foreignSettings = `{
  "model": "sonnet",
  "hooks": {
    "PreToolUse": [{"matcher": "Bash", "hooks": [{"type": "command", "command": "other-tool hook claude"}]}],
    "SubagentStart": [{"hooks": [{"type": "command", "command": "echo user-owned"}]}]
  }
}`

func TestRemovingStaleFilesNeverFollowsOrUnlinksASymlink(t *testing.T) {
	skill := Item{Rel: ".claude/skills/acp-worker/SKILL.md", Content: []byte("s"), Mode: 0o644}
	for name, link := range map[string]string{"skills folder": ".claude/skills", "skill folder": ".claude/skills/acp-worker", "the file": skill.Rel} {
		t.Run(name, func(t *testing.T) {
			l := scratch(t)
			if _, err := l.Apply([]Item{skill}, Options{}); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join(t.TempDir(), "mine")
			if err := os.Rename(l.abs(link), target); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(target, l.abs(link)); err != nil {
				t.Fatal(err)
			}
			if _, err := l.Apply(nil, Options{}); err != nil {
				t.Fatal(err)
			}
			if fi, err := os.Lstat(l.abs(link)); err != nil || fi.Mode()&fs.ModeSymlink == 0 {
				t.Fatalf("symlink was unlinked: %v", err)
			}
			if _, err := os.Stat(l.abs(skill.Rel)); err != nil {
				t.Fatalf("file behind the symlink was removed: %v", err)
			}
		})
	}
}

func TestPruneEmptyDirsStopsAtASymlink(t *testing.T) {
	l := scratch(t)
	link := filepath.Join(l.Home, "link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Fatal(err)
	}
	l.pruneEmptyDirs(link)
	if _, err := os.Lstat(link); err != nil {
		t.Fatalf("symlink was unlinked: %v", err)
	}
}

func TestPlanWritesNothing(t *testing.T) {
	l := scratch(t)
	before := snapshot(t, l.Home)
	acts, err := l.Plan(items(t, "bin"))
	if err != nil || len(acts) == 0 {
		t.Fatal(acts, err)
	}
	if after := snapshot(t, l.Home); !reflect.DeepEqual(before, after) {
		t.Fatal("plan wrote files")
	}
	if _, err := os.Stat(l.StateDir); !os.IsNotExist(err) {
		t.Fatal("plan created state dir")
	}
}

func TestApplyTwiceIsIdempotent(t *testing.T) {
	l := scratch(t)
	for i := 0; i < 2; i++ {
		if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
			t.Fatal(err)
		}
	}
	m, _ := l.loadManifest()
	if m.Generation != 1 {
		t.Fatalf("second identical apply bumped generation to %d", m.Generation)
	}
	for _, p := range []string{".claude/skills/acp-worker/SKILL.md", ".agents/skills/acp-worker/SKILL.md", ".claude/agents/acp-code-reviewer.md", ".gemini/agents/acp-ui-designer.md", ".cursor/agents/acp-code-reviewer.md", ".codex/agents/acp-implementer.toml", ".cursor/hooks.json", ".codex/hooks.json", ".local/bin/acp"} {
		if _, err := os.Stat(l.abs(p)); err != nil {
			t.Errorf("missing %s", p)
		}
	}
	if fi, _ := os.Stat(l.abs(".local/bin/acp")); fi.Mode().Perm() != 0o755 {
		t.Errorf("binary mode %v", fi.Mode())
	}
	b, _ := os.ReadFile(l.abs(".claude/agents/acp-code-reviewer.md"))
	if !strings.Contains(string(b), "\ntools: Read, Grep, Glob, Bash\n") {
		t.Errorf("reviewer must be read-only:\n%s", b)
	}
}

func TestHooksMergePreserveForeignAndRollback(t *testing.T) {
	l := scratch(t)
	os.MkdirAll(filepath.Dir(l.abs(".claude/settings.json")), 0o755)
	os.WriteFile(l.abs(".claude/settings.json"), []byte(foreignSettings), 0o644)
	for i := 0; i < 2; i++ {
		if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
			t.Fatal(err)
		}
	}
	var got struct {
		Model string
		Hooks map[string][]struct {
			Hooks []struct{ Command string }
		}
	}
	b, _ := os.ReadFile(l.abs(".claude/settings.json"))
	if err := json.Unmarshal(b, &got); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, b)
	}
	if got.Model != "sonnet" || len(got.Hooks["PreToolUse"]) != 1 || got.Hooks["PreToolUse"][0].Hooks[0].Command != "other-tool hook claude" {
		t.Fatalf("foreign settings lost:\n%s", b)
	}
	if n := len(got.Hooks["SubagentStart"]); n != 2 {
		t.Fatalf("want user hook + one acp hook, got %d:\n%s", n, b)
	}
	if !strings.Contains(string(b), "hook claude subagent-stop") {
		t.Fatal("acp hook missing")
	}
	if _, err := l.Rollback(nil, false); err != nil {
		t.Fatal(err)
	}
	var orig, back any
	json.Unmarshal([]byte(foreignSettings), &orig)
	b, _ = os.ReadFile(l.abs(".claude/settings.json"))
	json.Unmarshal(b, &back)
	if !reflect.DeepEqual(orig, back) {
		t.Fatalf("rollback did not restore foreign settings:\n%s", b)
	}
}

func TestConflictsWriteNothing(t *testing.T) {
	l := scratch(t)
	os.MkdirAll(filepath.Dir(l.abs(".claude/skills/acp-worker/SKILL.md")), 0o755)
	os.WriteFile(l.abs(".claude/skills/acp-worker/SKILL.md"), []byte("someone else's"), 0o644)
	before := snapshot(t, l.Home)
	_, err := l.Apply(items(t, "bin"), Options{})
	if !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), "not owned by acp") {
		t.Fatalf("got %v", err)
	}
	after := snapshot(t, l.Home)
	delete(after, filepath.Join(".local", "state", "acp", "install", "lock"))
	if !reflect.DeepEqual(before, after) {
		t.Fatal("conflict run changed files")
	}
}

func TestSymlinkedRootIsConflict(t *testing.T) {
	l := scratch(t)
	other := t.TempDir()
	os.Symlink(other, l.abs(".gemini"))
	_, err := l.Apply(items(t, "bin"), Options{})
	if !errors.Is(err, ErrConflict) || !strings.Contains(err.Error(), "symlink") {
		t.Fatalf("got %v", err)
	}
	if len(snapshot(t, other)) != 0 {
		t.Fatal("wrote through a symlink")
	}
	if _, err := os.Stat(l.abs(".claude")); !os.IsNotExist(err) {
		t.Fatal("partial write before conflict was detected")
	}
}

func TestDriftBlocksUpdateAndRollback(t *testing.T) {
	l := scratch(t)
	l.Apply(items(t, "v1"), Options{})
	os.WriteFile(l.abs(".claude/agents/acp-researcher.md"), []byte("edited"), 0o644)
	if _, err := l.Apply(items(t, "v2"), Options{}); !errors.Is(err, ErrConflict) {
		t.Fatalf("modified owned file overwritten: %v", err)
	}
	if _, err := l.Rollback(nil, false); err == nil || !strings.Contains(err.Error(), "drifted") {
		t.Fatalf("rollback over drift: %v", err)
	}
	if b, _ := os.ReadFile(l.abs(".claude/agents/acp-researcher.md")); string(b) != "edited" {
		t.Fatal("user edit lost")
	}
}

func TestInterruptedApplyRecovers(t *testing.T) {
	l := scratch(t)
	os.MkdirAll(filepath.Dir(l.abs(".claude/settings.json")), 0o755)
	os.WriteFile(l.abs(".claude/settings.json"), []byte(foreignSettings), 0o644)
	before := snapshot(t, l.Home)
	if _, err := l.Apply(items(t, "bin"), Options{FailAfter: 4}); err == nil {
		t.Fatal("expected injected failure")
	}
	if _, err := os.Stat(filepath.Join(l.StateDir, "pending.json")); err != nil {
		t.Fatal("journal missing after crash")
	}

	if _, err := l.Rollback(nil, false); err == nil {

	}
	after := snapshot(t, l.Home)
	for k := range after {
		if strings.HasPrefix(k, ".local/state") {
			delete(after, k)
		}
	}
	delete(before, "")
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("recovery left partial writes:\nbefore %v\nafter  %v", keys(before), keys(after))
	}

	if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
		t.Fatal(err)
	}
	m, _ := l.loadManifest()
	if m.Generation != 1 {
		t.Fatalf("generation %d", m.Generation)
	}
	if _, err := os.Stat(filepath.Join(l.StateDir, "pending.json")); !os.IsNotExist(err) {
		t.Fatal("pending not cleared")
	}
}

func keys(m map[string]string) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	return k
}

func TestRollbackExecutableAndGenerationZero(t *testing.T) {
	l := scratch(t)
	l.Apply(items(t, "v1"), Options{})
	l.Apply(items(t, "v2"), Options{})
	if b, _ := os.ReadFile(l.abs(".local/bin/acp")); string(b) != "v2" {
		t.Fatal("v2 not installed")
	}
	dry, err := l.Rollback(nil, true)
	if err != nil || len(dry) != 1 {
		t.Fatal(dry, err)
	}
	if b, _ := os.ReadFile(l.abs(".local/bin/acp")); string(b) != "v2" {
		t.Fatal("dry run changed the executable")
	}
	if _, err := l.Rollback(nil, false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(l.abs(".local/bin/acp")); string(b) != "v2" {
		t.Fatalf("an executable setup owns is not backed up, so it stays: %q", b)
	}
	if found, _ := filepath.Glob(filepath.Join(l.StateDir, "gen-*", "backup", ".local", "bin", "acp")); len(found) != 0 {
		t.Fatalf("backed up: %v", found)
	}
	os.WriteFile(l.abs(".claude/mine.txt"), []byte("foreign"), 0o644)
	zero := 0
	if _, err := l.Rollback(&zero, false); err != nil {
		t.Fatal(err)
	}
	left := snapshot(t, l.Home)
	for k := range left {
		if strings.HasPrefix(k, ".local/state") {
			delete(left, k)
		}
	}
	if len(left) != 1 || left[".claude/mine.txt"] != "foreign" {
		t.Fatalf("generation 0 should leave only foreign files: %v", keys(left))
	}
	if _, err := os.Stat(l.abs(".gemini")); !os.IsNotExist(err) {
		t.Error("empty managed directory not pruned")
	}
}

func TestInvalidSettingsIsConflict(t *testing.T) {
	l := scratch(t)
	os.MkdirAll(filepath.Dir(l.abs(".claude/settings.json")), 0o755)
	os.WriteFile(l.abs(".claude/settings.json"), []byte("{not json"), 0o644)
	if _, err := l.Apply(items(t, "bin"), Options{}); !errors.Is(err, ErrConflict) {
		t.Fatalf("got %v", err)
	}
	if b, _ := os.ReadFile(l.abs(".claude/settings.json")); string(b) != "{not json" {
		t.Fatal("invalid settings was overwritten")
	}
}

func TestFullRollbackLeavesNoEmptyManagedDirs(t *testing.T) {
	l := scratch(t)
	l.Apply(items(t, "bin"), Options{})
	zero := 0
	if _, err := l.Rollback(&zero, false); err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{".claude", ".gemini", ".local/bin"} {
		if _, err := os.Stat(l.abs(d)); !os.IsNotExist(err) {
			t.Errorf("%s left behind", d)
		}
	}
}

func TestConcurrentSetupIsRefused(t *testing.T) {
	l := scratch(t)
	os.MkdirAll(l.StateDir, 0o700)
	unlock, err := l.lock()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(items(t, "bin"), Options{}); !errors.Is(err, ErrLocked) {
		t.Fatalf("second setup ran while the first held the lock: %v", err)
	}
	if _, err := l.Rollback(nil, false); !errors.Is(err, ErrLocked) {
		t.Fatalf("rollback ran under the lock: %v", err)
	}
	unlock()
	if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
		t.Fatal(err)
	}
}

func TestSettingsModeIsPreserved(t *testing.T) {
	l := scratch(t)
	p := l.abs(".claude/settings.json")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(foreignSettings), 0o600)
	if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Fatalf("after apply: %v", fi.Mode().Perm())
	}
	if _, err := l.Rollback(nil, false); err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(p); fi.Mode().Perm() != 0o600 {
		t.Fatalf("after rollback: %v", fi.Mode().Perm())
	}
}

func TestHooksUpgradeFromBareACPLeavesOneHookPerEvent(t *testing.T) {
	l := scratch(t)
	p := l.abs(".claude/settings.json")
	os.MkdirAll(filepath.Dir(p), 0o755)
	os.WriteFile(p, []byte(foreignSettings), 0o600)
	prev := items(t, "bin")
	for i := range prev {
		if prev[i].IsHooks {
			prev[i].Hooks = map[string]string{
				"SubagentStart": "acp hook claude subagent-start",
				"SubagentStop":  "acp hook claude subagent-stop",
			}
		}
	}
	if _, err := l.Apply(prev, Options{}); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p)
	if n := strings.Count(string(b), "hook claude subagent-start"); n != 1 {
		t.Fatalf("want one start hook, got %d:\n%s", n, b)
	}
	if strings.Contains(string(b), `"acp hook claude`) {
		t.Fatalf("bare acp hook survived the upgrade:\n%s", b)
	}
	if !strings.Contains(string(b), `$HOME/.local/bin/acp`) {
		t.Fatalf("hooks do not use the installed binary:\n%s", b)
	}
	if !strings.Contains(string(b), "echo user-owned") {
		t.Fatalf("foreign hook lost:\n%s", b)
	}
}

func TestRollbackToGenerationZeroOnACleanHomeIsANoop(t *testing.T) {
	l := scratch(t)
	zero := 0
	did, err := l.Rollback(&zero, false)
	if err != nil || len(did) != 1 || !strings.Contains(did[0], "nothing to roll back") {
		t.Fatalf("%v %v", did, err)
	}
	if did, err = l.Rollback(nil, false); err != nil || !strings.Contains(did[0], "nothing to roll back") {
		t.Fatalf("default target: %v %v", did, err)
	}
	above := 3
	if _, err := l.Rollback(&above, false); err == nil {
		t.Fatal("a target above the current generation must stay an error")
	}
	l.Apply(items(t, "v1"), Options{})
	if _, err := l.Rollback(&zero, false); err != nil {
		t.Fatal(err)
	}
	if did, err = l.Rollback(&zero, false); err != nil || !strings.Contains(did[0], "nothing to roll back") {
		t.Fatalf("already at generation 0: %v %v", did, err)
	}
}

func TestRollbackAfterTheBinaryWasReplaced(t *testing.T) {
	l := scratch(t)
	if _, err := l.Apply(items(t, "v1"), Options{}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(l.abs(".local/bin/acp"), []byte("updated by install.sh"), 0o755); err != nil {
		t.Fatal(err)
	}
	zero := 0
	did, err := l.Rollback(&zero, false)
	if err != nil {
		t.Fatalf("rollback refused after a binary update: %v", err)
	}
	if b, _ := os.ReadFile(l.abs(".local/bin/acp")); string(b) != "updated by install.sh" {
		t.Fatalf("a replaced binary must be left alone: %q", b)
	}
	if !strings.Contains(strings.Join(did, "\n"), ".local/bin/acp") {
		t.Fatalf("rollback did not report the binary it left: %v", did)
	}
	left := snapshot(t, l.Home)
	for k := range left {
		if strings.HasPrefix(k, ".local/state") || k == ".local/bin/acp" {
			delete(left, k)
		}
	}
	if len(left) != 0 {
		t.Fatalf("agents, skills or hooks survived rollback: %v", keys(left))
	}
}

func TestApplyAfterTheBinaryWasReplacedUpdatesIt(t *testing.T) {
	l := scratch(t)
	l.Apply(items(t, "v1"), Options{})
	os.WriteFile(l.abs(".local/bin/acp"), []byte("updated by install.sh"), 0o755)
	if _, err := l.Apply(items(t, "v2"), Options{}); err != nil {
		t.Fatalf("setup must not treat an updated binary as a conflict: %v", err)
	}
	if b, _ := os.ReadFile(l.abs(".local/bin/acp")); string(b) != "v2" {
		t.Fatalf("binary not refreshed: %q", b)
	}
}

func TestInstallStampAndStatus(t *testing.T) {
	l := scratch(t)
	st, err := l.Status("v0.4.0")
	if err != nil || st.Generation != 0 || st.Stale {
		t.Fatalf("empty status: %+v %v", st, err)
	}
	its, err := DesiredWithVersionOpts([]byte("bin"), "v0.4.0", DesiredOpts{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(its, Options{Version: "v0.4.0"}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{".claude/agents/acp-code-reviewer.md", ".claude/skills/acp-worker/SKILL.md", ".codex/agents/acp-code-reviewer.toml"} {
		b, err := os.ReadFile(l.abs(p))
		if err != nil || !strings.Contains(string(b), "acp_version: v0.4.0") {
			t.Fatalf("%s missing stamp: %v\n%s", p, err, b)
		}
	}
	st, err = l.Status("v0.4.0")
	if err != nil || st.Generation != 1 || st.Version != "v0.4.0" || st.Stale || st.Files == 0 {
		t.Fatalf("fresh status: %+v %v", st, err)
	}
	st, err = l.Status("v0.5.0")
	if err != nil || !st.Stale {
		t.Fatalf("expected stale when binary is v0.5.0: %+v %v", st, err)
	}
}

func TestUpgradeRemovesTheBandThatOlderSetupInstalled(t *testing.T) {
	l := scratch(t)
	const band = ".claude/skills/acp-band/.claude-plugin/plugin.json"
	old := append(items(t, "bin"), Item{Rel: band, Content: []byte("{}"), Mode: 0o644})
	if _, err := l.Apply(old, Options{}); err != nil {
		t.Fatal(err)
	}
	acts, err := l.Plan(items(t, "bin"))
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range acts {
		if a.Rel == band {
			if a.Op != "remove" {
				t.Fatalf("op = %s, want remove", a.Op)
			}
			return
		}
	}
	t.Fatal("the old band file is not in the plan")
}

func TestDesiredOmitsClaudeEmbeddedSkillWhenAsked(t *testing.T) {
	full, err := DesiredWithVersionOpts([]byte("bin"), "v1", DesiredOpts{})
	if err != nil {
		t.Fatal(err)
	}
	trim, err := DesiredWithVersionOpts([]byte("bin"), "v1", DesiredOpts{OmitClaudeEmbeddedSkill: true})
	if err != nil {
		t.Fatal(err)
	}
	hasClaudeSkill := func(its []Item) bool {
		for _, it := range its {
			if strings.HasPrefix(it.Rel, ".claude/skills/") {
				return true
			}
		}
		return false
	}
	if !hasClaudeSkill(full) {
		t.Fatal("full desired should include claude skills")
	}
	if hasClaudeSkill(trim) {
		t.Fatal("trimmed desired should omit claude skills")
	}
	hasAgentsSkill := func(its []Item) bool {
		for _, it := range its {
			if strings.HasPrefix(it.Rel, ".agents/skills/") {
				return true
			}
		}
		return false
	}
	if !hasAgentsSkill(trim) {
		t.Fatal("trimmed desired should still include shared agent skills")
	}
}

func TestOmittingTheClaudeSkillKeepsEveryOtherClaudeFile(t *testing.T) {
	full, err := DesiredWithVersionOpts([]byte("bin"), "v1", DesiredOpts{})
	if err != nil {
		t.Fatal(err)
	}
	trim, err := DesiredWithVersionOpts([]byte("bin"), "v1", DesiredOpts{OmitClaudeEmbeddedSkill: true})
	if err != nil {
		t.Fatal(err)
	}
	kept := map[string]bool{}
	for _, it := range trim {
		kept[it.Rel] = true
	}
	for _, it := range full {
		if !kept[it.Rel] && !strings.HasPrefix(it.Rel, ".claude/skills/") {
			t.Errorf("%s was dropped; only .claude/skills/ may be left out", it.Rel)
		}
	}
}

func TestCommittedApplyWithALeftoverPendingFileIsNotUndone(t *testing.T) {
	l := scratch(t)
	v1 := Item{Rel: ".claude/skills/x/SKILL.md", Content: []byte("v1"), Mode: 0o644}
	v2 := v1
	v2.Content = []byte("v2")
	for _, it := range []Item{v1, v2} {
		if _, err := l.Apply([]Item{it}, Options{}); err != nil {
			t.Fatal(err)
		}
	}
	rec, err := os.ReadFile(filepath.Join(l.genDir(2), "changes.json"))
	if err != nil {
		t.Fatal(err)
	}
	pending := filepath.Join(l.StateDir, "pending.json")
	if err := os.WriteFile(pending, rec, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply([]Item{v2}, Options{}); err != nil {
		t.Fatalf("committed apply reported as modified: %v", err)
	}
	if b, _ := os.ReadFile(l.abs(v2.Rel)); string(b) != "v2" {
		t.Fatalf("committed file was undone: %q", b)
	}
	if _, err := os.Stat(pending); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("pending file left behind: %v", err)
	}
}

func TestRollbackLeavesFilesBehindASymlinkAlone(t *testing.T) {
	v1 := Item{Rel: ".claude/skills/x/SKILL.md", Content: []byte("v1"), Mode: 0o644}
	v2 := v1
	v2.Content = []byte("v2")
	for name, link := range map[string]string{"symlinked parent": ".claude/skills", "symlinked file": v1.Rel} {
		t.Run(name, func(t *testing.T) {
			l := scratch(t)
			for _, it := range []Item{v1, v2} {
				if _, err := l.Apply([]Item{it}, Options{}); err != nil {
					t.Fatal(err)
				}
			}
			moved := filepath.Join(t.TempDir(), "moved")
			if err := os.Rename(l.abs(link), moved); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(moved, l.abs(link)); err != nil {
				t.Fatal(err)
			}
			zero := 0
			did, err := l.Rollback(&zero, false)
			if err != nil {
				t.Fatal(did, err)
			}
			if b, err := os.ReadFile(l.abs(v1.Rel)); err != nil || string(b) != "v2" {
				t.Fatalf("file behind the symlink was changed: %q %v", b, err)
			}
			if fi, err := os.Lstat(l.abs(link)); err != nil || fi.Mode()&fs.ModeSymlink == 0 {
				t.Fatalf("symlink was replaced: %v", err)
			}
			if !strings.Contains(strings.Join(did, "\n"), "symlink") {
				t.Fatalf("no note about the skipped file: %q", did)
			}
		})
	}
}

func TestRollbackRemovesItsHooksFromASymlinkedSettingsFile(t *testing.T) {
	const rel = ".claude/settings.json"
	for name, foreign := range map[string]string{"user file": foreignSettings, "file acp created": ""} {
		t.Run(name, func(t *testing.T) {
			l := scratch(t)
			if foreign != "" {
				os.MkdirAll(filepath.Dir(l.abs(rel)), 0o755)
				os.WriteFile(l.abs(rel), []byte(foreign), 0o600)
			}
			if _, err := l.Apply(items(t, "bin"), Options{}); err != nil {
				t.Fatal(err)
			}
			moved := filepath.Join(t.TempDir(), "settings.json")
			if err := os.Rename(l.abs(rel), moved); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(moved, l.abs(rel)); err != nil {
				t.Fatal(err)
			}
			zero := 0
			if did, err := l.Rollback(&zero, false); err != nil {
				t.Fatal(did, err)
			}
			b, err := os.ReadFile(moved)
			if err != nil || strings.Contains(string(b), "hook claude subagent-stop") {
				t.Fatalf("acp hook left behind: %q %v", b, err)
			}
			if foreign != "" && !strings.Contains(string(b), "other-tool hook claude") {
				t.Fatalf("user hook lost: %s", b)
			}
			if fi, err := os.Lstat(l.abs(rel)); err != nil || fi.Mode()&fs.ModeSymlink == 0 {
				t.Fatalf("symlink was replaced: %v", err)
			}
		})
	}
}

func TestApplyNeverReplacesASymlinkedSettingsFile(t *testing.T) {
	const rel = ".claude/settings.json"
	l := scratch(t)
	real := filepath.Join(t.TempDir(), "settings.json")
	os.WriteFile(real, []byte(foreignSettings), 0o600)
	os.MkdirAll(filepath.Dir(l.abs(rel)), 0o755)
	if err := os.Symlink(real, l.abs(rel)); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(items(t, "bin"), Options{}); err == nil {
		t.Fatal("setup wrote over a symlinked settings file")
	}
	if fi, err := os.Lstat(l.abs(rel)); err != nil || fi.Mode()&fs.ModeSymlink == 0 {
		t.Fatalf("symlink was replaced: %v", err)
	}
}

func TestRollbackAfterSeveralBinaryUpdatesStillRemovesIt(t *testing.T) {
	l := scratch(t)
	for _, v := range []string{"v1", "v2", "v3"} {
		if _, err := l.Apply(items(t, v), Options{}); err != nil {
			t.Fatal(err)
		}
	}
	zero := 0
	if _, err := l.Rollback(&zero, false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(l.abs(".local/bin/acp")); !os.IsNotExist(err) {
		t.Fatalf("executable left behind: %v", err)
	}
}

func TestClaudeDirMovesOnlyTheClaudeFiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "cc")
	got, err := DesiredWithVersionOpts(nil, "", DesiredOpts{ClaudeDir: dir})
	if err != nil {
		t.Fatal(err)
	}
	moved := 0
	for _, it := range got {
		if strings.HasPrefix(it.Rel, ".claude/") {
			t.Fatalf("still under .claude: %s", it.Rel)
		}
		if strings.HasPrefix(it.Rel, dir+"/") {
			moved++
		}
	}
	if moved == 0 || moved == len(got) {
		t.Fatalf("%d of %d moved", moved, len(got))
	}
}

func TestRollbackNeverDowngradesFromAnOldBackup(t *testing.T) {
	l := scratch(t)
	for _, v := range []string{"v1", "v2"} {
		if _, err := l.Apply(items(t, v), Options{}); err != nil {
			t.Fatal(err)
		}
	}
	changes := filepath.Join(l.genDir(2), "changes.json")
	b, err := os.ReadFile(changes)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(changes, []byte(oldBinaryRecord(t, b)), 0o600); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(l.genDir(2), "backup", ".local", "bin")
	if err := os.MkdirAll(old, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "acp"), []byte("old binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(l.abs(binaryRel))
	one := 1
	if _, err := l.Rollback(&one, false); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(l.abs(binaryRel)); string(after) != string(before) {
		t.Fatalf("binary downgraded to %q", after)
	}
}

func oldBinaryRecord(t *testing.T, b []byte) []byte {
	t.Helper()
	var rec genRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		t.Fatal(err)
	}
	found := false
	for i := range rec.Changes {
		if rec.Changes[i].Rel == binaryRel {
			rec.Changes[i].Kept, rec.Changes[i].Had, found = false, true, true
		}
	}
	if !found {
		t.Fatal("generation 2 has no binary change")
	}
	out, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestNoopSetupRefreshesAStaleBinaryHash(t *testing.T) {
	l := scratch(t)
	if _, err := l.Apply(items(t, "v1"), Options{}); err != nil {
		t.Fatal(err)
	}
	m, err := l.loadManifest()
	if err != nil {
		t.Fatal(err)
	}
	want := m.Files[binaryRel]
	m.Files[binaryRel] = fileEntry{SHA: "stale", Mode: want.Mode}
	if err := l.saveManifest(m); err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(items(t, "v1"), Options{}); err != nil {
		t.Fatal(err)
	}
	if m, _ = l.loadManifest(); m.Files[binaryRel].SHA != want.SHA {
		t.Fatalf("binary hash stayed %q", m.Files[binaryRel].SHA)
	}
}
