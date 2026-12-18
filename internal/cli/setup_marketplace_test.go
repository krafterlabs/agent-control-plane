package cli

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"acp/internal/constants"
)

func TestSetupMarketplaceRunnerIsNotRealInTests(t *testing.T) {
	if reflect.ValueOf(setupExecRunner).Pointer() == reflect.ValueOf(realSetupExecRunner).Pointer() {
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
	wantAdd := constants.MARKETPLACE_WOULD_RUN_PREFIX + strings.Join(marketplaceAddArgv(), " ")
	wantInstall := constants.MARKETPLACE_WOULD_RUN_PREFIX + strings.Join(marketplaceInstallArgv(constants.MARKETPLACE_PLUGINS[0]), " ")
	if !strings.HasSuffix(out, wantAdd+"\n"+wantInstall+"\n") {
		t.Fatalf("plan tail missing marketplace lines:\n%s", out)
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
	if len(rec.argv) != 2 {
		t.Fatalf("want 2 exec calls, got %d %#v", len(rec.argv), rec.argv)
	}
	if strings.Join(rec.argv[0], " ") != strings.Join(marketplaceAddArgv(), " ") {
		t.Fatalf("add argv %v", rec.argv[0])
	}
	if strings.Join(rec.argv[1], " ") != strings.Join(marketplaceInstallArgv(constants.MARKETPLACE_PLUGINS[0]), " ") {
		t.Fatalf("install argv %v", rec.argv[1])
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
	rec.failInstall = true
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
	want := marketplaceArgvLine(marketplaceInstallArgv(constants.MARKETPLACE_PLUGINS[0]))
	if !strings.Contains(errs, constants.MARKETPLACE_PLUGINS[0]) || !strings.Contains(errs, want) {
		t.Fatalf("stderr %q", errs)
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
	if len(installed) != 1 || installed[0] != constants.MARKETPLACE_PLUGINS[0] {
		t.Fatalf("installed %#v", mp["installed"])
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
	want := constants.MARKETPLACE_WOULD_RUN_PREFIX + strings.Join(marketplaceUninstallArgv(constants.MARKETPLACE_PLUGINS[0]), " ")
	code, out, errs := h.run("setup", "--rollback", "-g", "--dry-run", "--binary", bin)
	if code != ExitOK || errs != "" {
		t.Fatalf("rollback %d %q %q", code, out, errs)
	}
	if !strings.Contains(out, want) {
		t.Fatalf("missing uninstall preview:\n%s", out)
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
	if len(rec.argv) != 1 {
		t.Fatalf("calls %v", rec.argv)
	}
	want := strings.Join(marketplaceUninstallArgv(constants.MARKETPLACE_PLUGINS[0]), " ")
	if strings.Join(rec.argv[0], " ") != want {
		t.Fatalf("got %v", rec.argv[0])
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
	argv          [][]string
	claudeFound   bool
	failAdd       bool
	failInstall   bool
	failUninstall bool
}

func installRecordingSetupExec(t *testing.T) *recordingSetupExec {
	t.Helper()
	rec := &recordingSetupExec{claudeFound: false}
	oldExec := setupExecRunner
	oldLook := setupClaudeLookPath
	setupExecRunner = func(ctx context.Context, argv []string) (int, string, string, error) {
		cp := append([]string(nil), argv...)
		rec.argv = append(rec.argv, cp)
		if len(cp) >= 2 && cp[1] == constants.CLAUDE_PLUGIN_MARKETPLACE {
			if rec.failAdd {
				return 1, "", "exists", nil
			}
			return 0, "", "", nil
		}
		if len(cp) >= 3 && cp[2] == constants.CLAUDE_PLUGIN_INSTALL && rec.failInstall {
			return 1, "", "fail", nil
		}
		if len(cp) >= 3 && cp[2] == constants.CLAUDE_PLUGIN_UNINSTALL && rec.failUninstall {
			return 1, "", "fail", nil
		}
		return 0, "", "", nil
	}
	setupClaudeLookPath = func(name string) (string, error) {
		if rec.claudeFound && name == constants.CLAUDE_BIN {
			return constants.CLAUDE_BIN, nil
		}
		return "", exec.ErrNotFound
	}
	t.Cleanup(func() {
		setupExecRunner = oldExec
		setupClaudeLookPath = oldLook
	})
	return rec
}
