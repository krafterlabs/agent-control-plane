package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupJSONReportsModeHomeAndChangedPaths(t *testing.T) {
	h := newHarness(t)
	scratch := t.TempDir()
	bin := filepath.Join(t.TempDir(), "acp-fake")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	code, text, errs := h.run("setup", "--plan", "--home", scratch, "--binary", bin)
	if code != ExitOK || !strings.Contains(text, "dry-run create .local/bin/acp\n") || strings.Contains(text, "\"mode\"") {
		t.Fatalf("plan text %d %q %q", code, text, errs)
	}

	code, out, errs := h.run("setup", "--json", "--plan", "--home", scratch, "--binary", bin)
	got := decodeSetupJSON(t, code, out, errs)
	if got.Mode != "plan" || got.Home != scratch || !setupChangedHas(got.Changed, ".local/bin/acp") || strings.Contains(out, "dry-run") {
		t.Fatalf("plan json %+v %q", got, out)
	}
	for _, rel := range got.Changed {
		if !strings.Contains(text, " "+rel+"\n") && !strings.Contains(text, " "+rel+" (") {
			t.Fatalf("json path %s missing from text", rel)
		}
	}
	if _, err := os.Stat(filepath.Join(scratch, ".local", "bin", "acp")); !os.IsNotExist(err) {
		t.Fatal("plan --json wrote files")
	}

	code, out, errs = h.run("setup", "--apply", "--json", "--home", scratch, "--binary", bin)
	got = decodeSetupJSON(t, code, out, errs)
	if got.Mode != "apply" || got.Home != scratch || !setupChangedHas(got.Changed, ".local/bin/acp") || strings.Contains(out, "create ") {
		t.Fatalf("apply json %+v %q", got, out)
	}
	if _, err := os.Stat(filepath.Join(scratch, ".local", "bin", "acp")); err != nil {
		t.Fatal(err)
	}

	code, text, errs = h.run("setup", "--apply", "--home", scratch, "--binary", bin)
	if code != ExitOK || text != "" {
		t.Fatalf("second apply text %d %q %q", code, text, errs)
	}
	code, out, errs = h.run("setup", "--apply", "--json", "--home", scratch, "--binary", bin)
	got = decodeSetupJSON(t, code, out, errs)
	if got.Mode != "apply" || got.Home != scratch || len(got.Changed) != 0 {
		t.Fatalf("noop apply json %+v %q", got, out)
	}

	code, out, errs = h.run("setup", "--rollback", "--dry-run", "--json", "--home", scratch)
	got = decodeSetupJSON(t, code, out, errs)
	if got.Mode != "rollback" || got.Home != scratch || !setupChangedHas(got.Changed, "undo generation 1") || strings.Contains(out, "dry-run") {
		t.Fatalf("rollback json %+v %q", got, out)
	}
	if _, err := os.Stat(filepath.Join(scratch, ".local", "bin", "acp")); err != nil {
		t.Fatal("dry-run rollback removed the binary")
	}

	code, text, errs = h.run("setup", "--rollback", "--dry-run", "--home", scratch)
	if code != ExitOK || !strings.Contains(text, "dry-run undo generation 1\n") || strings.Contains(text, "\"mode\"") {
		t.Fatalf("rollback text %d %q %q", code, text, errs)
	}

	code, out, errs = h.run("setup", "--rollback", "--json", "--home", scratch, "--generation", "0")
	got = decodeSetupJSON(t, code, out, errs)
	if got.Mode != "rollback" || got.Home != scratch || len(got.Changed) == 0 {
		t.Fatalf("rollback apply json %+v %q", got, out)
	}
	if _, err := os.Stat(filepath.Join(scratch, ".local", "bin", "acp")); !os.IsNotExist(err) {
		t.Fatalf("binary survived rollback: %v", err)
	}
}

func decodeSetupJSON(t *testing.T, code int, out, errs string) struct {
	Mode    string   `json:"mode"`
	Home    string   `json:"home"`
	Changed []string `json:"changed"`
} {
	t.Helper()
	var got struct {
		Mode    string   `json:"mode"`
		Home    string   `json:"home"`
		Changed []string `json:"changed"`
	}
	if code != ExitOK || json.Unmarshal([]byte(out), &got) != nil || !json.Valid([]byte(out)) {
		t.Fatalf("json %d %q %q", code, out, errs)
	}
	return got
}

func setupChangedHas(changed []string, want string) bool {
	for _, c := range changed {
		if c == want || strings.Contains(c, want) {
			return true
		}
	}
	return false
}
