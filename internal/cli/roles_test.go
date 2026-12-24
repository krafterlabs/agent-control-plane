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
