package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"acp/internal/constants"
	"acp/internal/install"
	"acp/internal/marketplace"
)

func TestSetupMarketplaceRunnerIsNotRealInTests(t *testing.T) {
	if reflect.ValueOf(marketplace.Exec).Pointer() != reflect.ValueOf(stubSetupExecRunner).Pointer() {
		t.Fatal("real marketplace runner must not run in tests")
	}
}

func TestSetupPlanGlobalEndsWithMarketplaceWouldRun(t *testing.T) {
	h := newHarness(t)
	scratch := t.TempDir()
	h.env["ACP_INSTALL_HOME"] = scratch
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, errs := h.run("setup", "--plan", "-g", "--binary", bin)
	if code != ExitOK || errs != "" {
		t.Fatalf("plan %d %q %q", code, out, errs)
	}
	wantAdd := constants.MARKETPLACE_WOULD_RUN_PREFIX + strings.Join(marketplace.AddArgv(), " ")
	var tail strings.Builder
	tail.WriteString(wantAdd)
	tail.WriteString("\n")
	for _, p := range constants.MARKETPLACE_PLUGINS {
		tail.WriteString(constants.MARKETPLACE_WOULD_RUN_PREFIX + strings.Join(marketplace.InstallArgv(p), " "))
		tail.WriteString("\n")
	}
	if !strings.HasSuffix(out, tail.String()) {
		t.Fatalf("plan tail missing marketplace lines:\n%s", out)
	}
}

func TestSetupPlanGlobalRealHomeOmitsClaudeEmbeddedSkill(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", h.home)
	code, out, errs := h.run("setup", "--plan", "-g", "--binary", bin)
	if code != ExitOK || errs != "" {
		t.Fatalf("plan %d %q %q", code, out, errs)
	}
	if strings.Contains(out, "dry-run create .claude/skills/acp-") {
		t.Fatalf("plan should omit claude embedded skills:\n%s", out)
	}
}

func TestSetupApplyGlobalRealHomeRunsMarketplace(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", h.home)
	code, _, errs := h.run("setup", "--apply", "-g", "--binary", bin)
	if code != ExitOK || errs != "" {
		t.Fatalf("apply %d %q", code, errs)
	}
	want := []string{"claude plugin marketplace add krafterlabs/skills", "claude plugin marketplace update krafterlabs"}
	for _, p := range constants.MARKETPLACE_PLUGINS {
		want = append(want, "claude plugin install "+p+"@krafterlabs", "claude plugin update "+p+"@krafterlabs")
	}
	var got []string
	for _, argv := range rec.argv {
		got = append(got, strings.Join(argv, " "))
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("an installed plugin must also be updated:\n%s", strings.Join(got, "\n"))
	}
}

func TestSetupApplyGlobalScratchHomeSkipsMarketplaceExec(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h := newHarness(t)
	scratch := t.TempDir()
	h.env["ACP_INSTALL_HOME"] = scratch
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, _, errs := h.run("setup", "--apply", "-g", "--binary", bin)
	if code != ExitOK || errs != "" {
		t.Fatalf("apply %d %q", code, errs)
	}
	if len(rec.argv) != 0 {
		t.Fatalf("scratch apply ran marketplace: %v", rec.argv)
	}
}

func TestSetupApplyGlobalMarketplaceFailureStillExitZero(t *testing.T) {
	rec := installRecordingSetupExec(t)
	rec.failInstallPlugin = constants.MARKETPLACE_PLUGINS[1]
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", h.home)
	code, _, errs := h.run("setup", "--apply", "-g", "--binary", bin)
	if code != ExitOK {
		t.Fatalf("apply code %d", code)
	}
	want := marketplace.ArgvLine(marketplace.InstallArgv(rec.failInstallPlugin))
	if !strings.Contains(errs, rec.failInstallPlugin) || !strings.Contains(errs, want) {
		t.Fatalf("stderr %q", errs)
	}
}

func TestSetupApplyGlobalAcpPluginFailureFallsBackEmbedded(t *testing.T) {
	rec := installRecordingSetupExec(t)
	rec.failInstallPlugin = constants.MARKETPLACE_PLUGINS[0]
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", h.home)
	code, _, errs := h.run("setup", "--apply", "-g", "--binary", bin)
	if code != ExitOK {
		t.Fatalf("apply code %d", code)
	}
	wantWarn := fmt.Sprintf(constants.MARKETPLACE_WARN_ACP_FALLBACK_FMT, marketplace.ArgvLine(marketplace.InstallArgv(constants.MARKETPLACE_PLUGINS[0])))
	if !strings.Contains(errs, wantWarn) {
		t.Fatalf("stderr %q", errs)
	}
	skill := filepath.Join(h.home, ".claude", "skills", "acp-worker", "SKILL.md")
	if _, err := os.Stat(skill); err != nil {
		t.Fatalf("embedded skill missing: %v", err)
	}
}

func TestSetupApplyGlobalNoClaudeWarnsAndSucceeds(t *testing.T) {
	rec := installRecordingSetupExec(t)
	rec.claudeFound = false
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", h.home)
	code, _, errs := h.run("setup", "--apply", "-g", "--binary", bin)
	if code != ExitOK || len(rec.argv) != 0 {
		t.Fatalf("code %d calls %v", code, rec.argv)
	}
	if !strings.Contains(errs, "warning:") || !strings.Contains(errs, constants.CLAUDE_BIN) {
		t.Fatalf("stderr %q", errs)
	}
}

func TestSetupApplyGlobalJSONMarketplace(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", h.home)
	code, out, errs := h.run("setup", "--apply", "-g", "--json", "--binary", bin)
	if code != ExitOK || errs != "" {
		t.Fatalf("apply %d %q %q", code, out, errs)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	mp, ok := got["marketplace"].(map[string]any)
	if !ok {
		t.Fatalf("marketplace %#v", got["marketplace"])
	}
	if mp["repo"] != constants.MARKETPLACE_REPO {
		t.Fatalf("repo %#v", mp["repo"])
	}
	installed, _ := mp["installed"].([]any)
	if len(installed) != len(constants.MARKETPLACE_PLUGINS) {
		t.Fatalf("installed %#v", mp["installed"])
	}
	for i, p := range constants.MARKETPLACE_PLUGINS {
		if installed[i] != p {
			t.Fatalf("installed[%d] %#v", i, installed[i])
		}
	}
	if mp["claude_skill"] != constants.MARKETPLACE_CLAUDE_SKILL_PLUGIN {
		t.Fatalf("claude_skill %#v", mp["claude_skill"])
	}
}

func TestSetupApplyGlobalNoMarketplaceJSONSkipped(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h := newHarness(t)
	scratch := t.TempDir()
	h.env["ACP_INSTALL_HOME"] = scratch
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	code, out, errs := h.run("setup", "--apply", "-g", "--json", "--no-marketplace", "--binary", bin)
	if code != ExitOK || errs != "" {
		t.Fatalf("apply %d %q %q", code, out, errs)
	}
	var got map[string]any
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	mp := got["marketplace"].(map[string]any)
	if mp["skipped"] != true || len(rec.argv) != 0 {
		t.Fatalf("skipped %#v calls %v", mp, rec.argv)
	}
}

func TestSetupRollbackGlobalDryRunWouldUninstall(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	t.Setenv("HOME", h.home)
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := h.run("setup", "--apply", "-g", "--binary", bin); code != ExitOK {
		t.Fatal(code)
	}
	rec.argv = nil
	code, out, errs := h.run("setup", "--rollback", "-g", "--dry-run", "--binary", bin)
	if code != ExitOK || errs != "" {
		t.Fatalf("rollback %d %q %q", code, out, errs)
	}
	for _, p := range constants.MARKETPLACE_PLUGINS {
		want := constants.MARKETPLACE_WOULD_RUN_PREFIX + strings.Join(marketplace.UninstallArgv(p), " ")
		if !strings.Contains(out, want) {
			t.Fatalf("missing uninstall preview %s:\n%s", p, out)
		}
	}
	if len(rec.argv) != 0 {
		t.Fatalf("dry run executed %v", rec.argv)
	}
}

func TestSetupRollbackGlobalRunsUninstall(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	t.Setenv("HOME", h.home)
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := h.run("setup", "--apply", "-g", "--binary", bin); code != ExitOK {
		t.Fatal(code)
	}
	rec.argv = nil
	code, _, errs := h.run("setup", "--rollback", "-g", "--generation", "0")
	if code != ExitOK || errs != "" {
		t.Fatalf("rollback %d %q", code, errs)
	}
	if len(rec.argv) != len(constants.MARKETPLACE_PLUGINS) {
		t.Fatalf("calls %v", rec.argv)
	}
	for i, p := range constants.MARKETPLACE_PLUGINS {
		want := strings.Join(marketplace.UninstallArgv(p), " ")
		if strings.Join(rec.argv[i], " ") != want {
			t.Fatalf("got %v", rec.argv[i])
		}
	}
}

func TestSetupRollbackGlobalScratchHomeNeverTouchesClaudePlugins(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h := newHarness(t)
	h.env["ACP_INSTALL_HOME"] = t.TempDir()
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := h.run("setup", "--apply", "-g", "--binary", bin); code != ExitOK {
		t.Fatal(code)
	}
	for _, args := range [][]string{{"setup", "--rollback", "-g", "--generation", "0"}, {"setup", "--rollback", "-g", "--dry-run"}} {
		code, out, _ := h.run(args...)
		if code != ExitOK {
			t.Fatalf("%v %d", args, code)
		}
		if strings.Contains(out, constants.MARKETPLACE_WOULD_RUN_PREFIX) {
			t.Fatalf("scratch rollback previews a plugin command:\n%s", out)
		}
	}
	if len(rec.argv) != 0 {
		t.Fatalf("scratch rollback ran %v", rec.argv)
	}
}

type recordingSetupExec struct {
	argv              [][]string
	claudeFound       bool
	failAdd           bool
	failInstall       bool
	failInstallPlugin string
	failUninstall     bool
}

func installRecordingSetupExec(t *testing.T) *recordingSetupExec {
	t.Helper()
	rec := &recordingSetupExec{claudeFound: false}
	oldExec := marketplace.Exec
	oldLook := marketplace.LookPath
	marketplace.Exec = func(ctx context.Context, argv []string) (int, string, string, error) {
		cp := append([]string(nil), argv...)
		rec.argv = append(rec.argv, cp)
		if len(cp) >= 2 && cp[1] == constants.CLAUDE_PLUGIN_MARKETPLACE {
			if rec.failAdd {
				return 1, "", "exists", nil
			}
			return 0, "", "", nil
		}
		if len(cp) >= 3 && cp[2] == constants.CLAUDE_PLUGIN_INSTALL {
			if rec.failInstall {
				return 1, "", "fail", nil
			}
			if rec.failInstallPlugin != "" && cp[len(cp)-1] == marketplace.PluginRef(rec.failInstallPlugin) {
				return 1, "", "fail", nil
			}
		}
		if len(cp) >= 3 && cp[2] == constants.CLAUDE_PLUGIN_UNINSTALL && rec.failUninstall {
			return 1, "", "fail", nil
		}
		return 0, "", "", nil
	}
	marketplace.LookPath = func(name string) (string, error) {
		if rec.claudeFound && name == constants.CLAUDE_BIN {
			return constants.CLAUDE_BIN, nil
		}
		return "", exec.ErrNotFound
	}
	t.Cleanup(func() {
		marketplace.Exec = oldExec
		marketplace.LookPath = oldLook
	})
	return rec
}

func TestSetupApplyGlobalTurnsPluginAutoUpdateOn(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	rec.claudeFound = true
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", h.home)
	if code, _, errs := h.run("setup", "--apply", "-g", "--binary", bin); code != ExitOK || errs != "" {
		t.Fatalf("apply %d %q", code, errs)
	}
	b, err := os.ReadFile(filepath.Join(h.home, ".claude", "settings.json"))
	if err != nil || !strings.Contains(string(b), `"autoUpdate": true`) || !strings.Contains(string(b), `"hooks"`) {
		t.Fatalf("%v %s", err, b)
	}
}

func globalSetupHarness(t *testing.T, rec *recordingSetupExec) (*harness, func(content string) string) {
	t.Helper()
	h := newHarness(t)
	h.env["HOME"] = h.home
	delete(h.env, "ACP_INSTALL_HOME")
	t.Setenv("HOME", h.home)
	rec.claudeFound = true
	return h, func(content string) string {
		bin := filepath.Join(t.TempDir(), "acp-fake")
		if err := os.WriteFile(bin, []byte("#!/bin/sh\n# "+content+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return bin
	}
}

func generation(t *testing.T, home string) int {
	t.Helper()
	l := install.Layout{Home: home, StateDir: filepath.Join(home, "install", "go")}
	st, err := l.Status("")
	if err != nil {
		t.Fatal(err)
	}
	return st.Generation
}

func TestSetupRollbackKeepsPluginsUnlessItReachesGenerationZero(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h, bin := globalSetupHarness(t, rec)
	rec.failInstallPlugin = constants.MARKETPLACE_PLUGINS[0]
	if code, _, errs := h.run("setup", "--rollback", "-g"); code != ExitOK || len(rec.argv) != 0 {
		t.Fatalf("no-op rollback ran %v (%d %q)", rec.argv, code, errs)
	}
	for _, v := range []string{"one", "two"} {
		if code, _, errs := h.run("setup", "-g", "--binary", bin(v)); code != ExitOK {
			t.Fatal(code, errs)
		}
		if err := os.Remove(filepath.Join(h.home, ".claude", "agents", "acp-code-reviewer.md")); err != nil {
			t.Fatal(err)
		}
	}
	rec.argv = nil
	if code, _, _ := h.run("setup", "--rollback", "-g", "--generation", "9"); code == ExitOK || len(rec.argv) != 0 {
		t.Fatalf("refused rollback ran %v", rec.argv)
	}
	if code, _, errs := h.run("setup", "-g", "--binary", bin("three")); code != ExitOK {
		t.Fatal(code, errs)
	}
	rec.argv = nil
	if generation(t, h.home) < 2 {
		t.Fatalf("generation %d", generation(t, h.home))
	}
	if code, _, errs := h.run("setup", "--rollback", "-g"); code != ExitOK || len(rec.argv) != 0 {
		t.Fatalf("one-step rollback ran %v (%d %q)", rec.argv, code, errs)
	}
}

func TestSetupWithAFailingPluginAddsOneGeneration(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h, bin := globalSetupHarness(t, rec)
	rec.failInstallPlugin = constants.MARKETPLACE_PLUGINS[0]
	exe := bin("one")
	for range 2 {
		if code, _, errs := h.run("setup", "-g", "--binary", exe); code != ExitOK {
			t.Fatal(code, errs)
		}
		if got := generation(t, h.home); got != 1 {
			t.Fatalf("generation %d, want 1", got)
		}
	}
}

func TestSetupGlobalWritesClaudeFilesToTheConfigDir(t *testing.T) {
	rec := installRecordingSetupExec(t)
	h, bin := globalSetupHarness(t, rec)
	rec.claudeFound = false
	dir := filepath.Join(t.TempDir(), "claude-config")
	h.env["CLAUDE_CONFIG_DIR"] = dir
	if code, _, errs := h.run("setup", "-g", "--binary", bin("one")); code != ExitOK {
		t.Fatal(code, errs)
	}
	for _, rel := range []string{"settings.json", "agents/acp-code-reviewer.md", "skills/acp-worker/SKILL.md"} {
		if _, err := os.Stat(filepath.Join(dir, rel)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Stat(filepath.Join(h.home, ".claude")); !os.IsNotExist(err) {
		t.Fatalf("~/.claude was written: %v", err)
	}
	delete(h.env, "CLAUDE_CONFIG_DIR")
	if code, _, errs := h.run("setup", "--rollback", "-g", "--generation", "0"); code != ExitOK {
		t.Fatal(code, errs)
	}
	if _, err := os.Stat(filepath.Join(dir, "agents", "acp-code-reviewer.md")); !os.IsNotExist(err) {
		t.Fatalf("rollback without the variable left the agent: %v", err)
	}
}
