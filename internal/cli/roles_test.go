package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"acp/internal/app"
)

func TestRolesCommands(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("roles", "path")
	if code != ExitOK || errs != "" || !strings.HasSuffix(strings.TrimSpace(out), "roles") {
		t.Fatalf("path: %d %q %q", code, out, errs)
	}
	if code, out, _ := h.run("roles"); code != ExitOK || !strings.Contains(out, "implementer") {
		t.Fatalf("list: %d %q", code, out)
	}
	if code, out, _ := h.run("roles", "list", "--json"); code != ExitOK {
		t.Fatalf("list json: %d", code)
	} else {
		var rows []map[string]any
		if err := json.Unmarshal([]byte(out), &rows); err != nil || len(rows) == 0 {
			t.Fatalf("bad json: %v %q", err, out)
		}
	}
	if code, out, errs := h.run("roles", "add", "auditor", "--access", "read", "--description", "Audits code.", "--body", "Check invariants."); code != ExitOK || !strings.Contains(out, "auditor.md") {
		t.Fatalf("add: %d %q %q", code, out, errs)
	}
	if code, _, _ := h.run("roles", "add", "auditor", "--description", "Dup", "--body", "Body"); code != ExitError {
		t.Fatalf("dup add must fail: %d", code)
	}
	if code, out, _ := h.run("roles"); code != ExitOK || !strings.Contains(out, "auditor") || !strings.Contains(out, "custom") {
		t.Fatalf("list missing custom role: %d %q", code, out)
	}
	ed := filepath.Join(t.TempDir(), "ed.sh")
	os.WriteFile(ed, []byte("#!/bin/sh\nprintf -- '---\\nname: auditor\\ndescription: Updated.\\naccess: write\\n---\\nUpdated body.\\n' >\"$1\"\n"), 0o755)
	atTerminal(t)
	h.env["EDITOR"] = ed
	if code, _, errs := h.run("roles", "edit", "auditor"); code != ExitOK {
		t.Fatalf("edit: %d %q", code, errs)
	}
	if code, out, _ := h.run("roles", "list"); code != ExitOK || !strings.Contains(out, "Updated.") {
		t.Fatalf("edited role missing: %d %q", code, out)
	}
	if code, _, _ := h.run("roles", "bogus"); code != ExitUsage {
		t.Fatalf("bogus: %d", code)
	}
}

func TestRolesEditRejectsBadNameBeforeOpeningEditor(t *testing.T) {
	h := newHarness(t)
	atTerminal(t)
	h.env["EDITOR"] = "false"
	code, _, errs := h.run("roles", "edit", "../evil")
	if code != ExitUsage || strings.Contains(errs, "exit status") {
		t.Fatalf("code=%d errs=%q", code, errs)
	}
}

func TestRolesEditOfABuiltinKeepsItsTools(t *testing.T) {
	h := newHarness(t)
	atTerminal(t)
	h.env["EDITOR"] = "true"
	if code, _, errs := h.run("roles", "edit", "code-reviewer"); code != ExitOK {
		t.Fatalf("edit: %d %q", code, errs)
	}
	paths, err := app.ResolvePaths(func(k string) string { return h.env[k] })
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(paths.RolesDir(), "code-reviewer.md"))
	if err != nil || !strings.Contains(string(b), "tools: [Read, Grep, Glob, Bash]") {
		t.Fatalf("seeded role lost its tools: %v\n%s", err, b)
	}
}

func TestRolesRemoveAndRestore(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	if code, out, errs := h.run("roles", "remove", "implementer"); code != ExitOK || !strings.Contains(out, "acp setup -g") {
		t.Fatalf("remove: %d %q %q", code, out, errs)
	}
	if _, out, _ := h.run("roles"); strings.Contains(out, "\nimplementer ") || !strings.Contains(out, "removed: implementer") {
		t.Fatalf("list after remove: %q", out)
	}
	if code, _, errs := h.run("launch", "implementer", "--text", "a"); code == ExitOK || !strings.Contains(errs, "acp roles restore implementer") {
		t.Fatalf("launch of a removed role: %d %q", code, errs)
	}
	if code, _, errs := h.run("roles", "add", "implementer", "--description", "D", "--body", "B", "--force"); code != ExitError || !strings.Contains(errs, "restore") {
		t.Fatalf("add over a removed role: %d %q", code, errs)
	}
	if code, _, _ := h.run("roles", "remove", "implementer"); code != ExitError {
		t.Fatalf("second remove: %d", code)
	}
	if code, _, errs := h.run("roles", "restore", "implementer"); code != ExitOK {
		t.Fatalf("restore: %d %q", code, errs)
	}
	if code, _, errs := h.run("launch", "--preview", "implementer", "--text", "a"); code != ExitOK {
		t.Fatalf("launch after restore: %d %q", code, errs)
	}
	if code, _, _ := h.run("roles", "restore", "implementer"); code != ExitError {
		t.Fatalf("restore of an active role: %d", code)
	}
	if code, _, _ := h.run("roles", "remove", "nope"); code != ExitError {
		t.Fatalf("remove unknown: %d", code)
	}
	if code, _, _ := h.run("roles", "remove", "../evil"); code != ExitUsage {
		t.Fatalf("remove a bad name: %d", code)
	}
}

func TestRolesRemoveKeepsACustomFile(t *testing.T) {
	h := newHarness(t)
	h.run("roles", "add", "auditor", "--description", "Audits.", "--body", "Check invariants.")
	if code, _, errs := h.run("roles", "remove", "auditor"); code != ExitOK {
		t.Fatalf("remove: %d %q", code, errs)
	}
	if code, _, errs := h.run("roles", "restore", "auditor"); code != ExitOK {
		t.Fatalf("restore: %d %q", code, errs)
	}
	if _, out, _ := h.run("roles", "show", "auditor"); !strings.Contains(out, "Check invariants.") {
		t.Fatalf("custom body lost: %q", out)
	}
}

func TestRolesShow(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("roles", "show", "code-reviewer")
	if code != ExitOK {
		t.Fatalf("show: %d %q", code, errs)
	}
	for _, want := range []string{"code-reviewer", "read", "built-in", "small", "complex", "review", "claude opus", "## Steps"} {
		if !strings.Contains(out, want) {
			t.Errorf("show is missing %q:\n%s", want, out)
		}
	}
	code, out, _ = h.run("roles", "show", "implementer", "--json")
	var got struct {
		Name   string              `json:"name"`
		Routes map[string][]string `json:"routes"`
		Now    map[string]string   `json:"now"`
	}
	if err := json.Unmarshal([]byte(out), &got); code != ExitOK || err != nil || got.Now["complex"] == "" || len(got.Routes["complex"]) == 0 {
		t.Fatalf("show json: %d %v %q", code, err, out)
	}
	if code, _, _ := h.run("roles", "show", "nope"); code != ExitError {
		t.Fatalf("show unknown: %d", code)
	}
}

func TestSetupDeletesTheAgentsOfARemovedRole(t *testing.T) {
	h := newHarness(t)
	home := t.TempDir()
	agent := filepath.Join(home, ".claude", "agents", "acp-general.md")
	if code, _, errs := h.run("setup", "--home", home, "--apply"); code != ExitOK {
		t.Fatalf("setup: %d %q", code, errs)
	}
	if _, err := os.Stat(agent); err != nil {
		t.Fatal(err)
	}
	h.run("roles", "remove", "general")
	if code, _, errs := h.run("setup", "--home", home, "--apply"); code != ExitOK {
		t.Fatalf("second setup: %d %q", code, errs)
	}
	if _, err := os.Stat(agent); !os.IsNotExist(err) {
		t.Fatalf("agent of a removed role is still there: %v", err)
	}
}
