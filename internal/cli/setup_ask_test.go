package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupGlobalAsksOnceToKeepTheComputerAwake(t *testing.T) {
	h := newHarness(t)
	h.env["ACP_INSTALL_HOME"] = t.TempDir()
	old := setupAskTTY
	setupAskTTY = func(IO) bool { return true }
	t.Cleanup(func() { setupAskTTY = old })
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	h.in = "\n"
	code, out, errs := h.run("setup", "-g", "--binary", bin)
	if code != ExitOK || !strings.Contains(out, "Keep the computer awake") {
		t.Fatalf("first setup did not ask: %d %q %q", code, out, errs)
	}
	b, _ := os.ReadFile(filepath.Join(h.home, "config.yml"))
	if !strings.Contains(string(b), "keep_awake: \"yes\"") && !strings.Contains(string(b), "keep_awake: yes") {
		t.Fatalf("the default answer was not saved as yes:\n%s", b)
	}
	h.in = "n\n"
	if _, out, _ := h.run("setup", "-g", "--binary", bin); strings.Contains(out, "Keep the computer awake") {
		t.Fatalf("setup asked again after an answer was saved:\n%s", out)
	}
	setupAskTTY = func(IO) bool { return false }
	h2 := newHarness(t)
	h2.env["ACP_INSTALL_HOME"] = t.TempDir()
	if _, out, _ := h2.run("setup", "-g", "--binary", bin); strings.Contains(out, "Keep the computer awake") {
		t.Fatalf("setup asked without a terminal:\n%s", out)
	}
}
