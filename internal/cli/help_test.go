package cli

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestTopLevelHelpGolden(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("-h")
	if code != ExitOK || errs != "" {
		t.Fatalf("%d %q", code, errs)
	}
	path := filepath.Join(TESTDATA, "help_top.golden")
	if *update {
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if out != string(want) {
		t.Fatalf("top-level help changed:\n%s", out)
	}
	for _, args := range [][]string{nil, {"help"}, {"--help"}} {
		if _, again, _ := h.run(args...); again != out {
			t.Fatalf("%v prints different help", args)
		}
	}
}

func TestEveryCommandHasDescriptionUsageAndExample(t *testing.T) {
	seen := map[string]bool{}
	for _, e := range commandTable {
		if e.Name == "" || e.Desc == "" || e.Usage == "" || e.Example == "" {
			t.Errorf("incomplete help entry %+v", e)
		}
		if seen[e.Name] {
			t.Errorf("duplicate help entry %s", e.Name)
		}
		seen[e.Name] = true
		if !strings.HasPrefix(e.Usage, "acp "+e.Name) {
			t.Errorf("%s usage %q does not start with the command", e.Name, e.Usage)
		}
	}
	for _, name := range []string{"role", "launch", "status", "report", "close", "rework", "quota", "tui", "dashboard", "doctor", "tick", "version", "setup", "state", "hook", "config", "roles", "graph", "completion", "update"} {
		if !seen[name] {
			t.Errorf("command %s has no help entry", name)
		}
	}
}

func TestHelpCommandEqualsDashHAndExitsZero(t *testing.T) {
	h := newHarness(t)
	for _, e := range commandTable {
		code, viaFlag, errs := h.run(e.Name, "-h")
		if code != ExitOK || errs != "" {
			t.Errorf("%s -h: exit %d stderr %q", e.Name, code, errs)
		}
		code, viaHelp, errs := h.run("help", e.Name)
		if code != ExitOK || errs != "" || viaHelp != viaFlag {
			t.Errorf("help %s differs from %s -h (exit %d %q)", e.Name, e.Name, code, errs)
		}
		for _, part := range []string{e.Desc, "Usage:", e.Usage, "Example:", e.Example} {
			if !strings.Contains(viaFlag, part) {
				t.Errorf("%s -h lacks %q:\n%s", e.Name, part, viaFlag)
			}
		}
	}
}

func TestReportCloseReworkUsageIncludesJSON(t *testing.T) {
	for _, name := range []string{"report", "close", "rework"} {
		e, ok := helpEntryFor(name)
		if !ok || !strings.Contains(e.Usage, "[--json]") {
			t.Errorf("%s usage %q", name, e.Usage)
		}
	}
}

func TestHelpListsFlagsWithDefaults(t *testing.T) {
	h := newHarness(t)
	_, out, _ := h.run("launch", "-h")
	for _, want := range []string{"Flags:", "-preview", "-brief", "-json"} {
		if !strings.Contains(out, want) {
			t.Errorf("launch -h lacks %q:\n%s", want, out)
		}
	}
	_, out, _ = h.run("quota", "-h")
	if !strings.Contains(out, "-json") || strings.Contains(out, "-pool") || strings.Contains(out, "record") {
		t.Errorf("quota -h should offer only -json:\n%s", out)
	}
	_, out, _ = h.run("setup", "--help")
	for _, want := range []string{"-g", "-no-marketplace"} {
		if !strings.Contains(out, want) {
			t.Errorf("setup --help lacks %q:\n%s", want, out)
		}
	}
}

func TestAliasesShareHelp(t *testing.T) {
	h := newHarness(t)
	_, a, _ := h.run("pick", "-h")
	_, b, _ := h.run("launch", "-h")
	_, c, _ := h.run("help", "queue")
	_, d, _ := h.run("status", "-h")
	if a != b || c != d {
		t.Fatal("aliases print different help")
	}
}

func TestUnknownCommandPointsToHelp(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("frobnicate")
	if code != ExitUsage || out != "" || !strings.Contains(errs, "acp help") {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	code, out, errs = h.run("help", "frobnicate")
	if code != ExitUsage || out != "" || !strings.Contains(errs, "acp help") {
		t.Fatalf("help unknown: %d %q %q", code, out, errs)
	}
}

func TestUsageErrorsStayOnStderr(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("launch", "--nope")
	if code != ExitUsage || out != "" || errs == "" {
		t.Fatalf("%d %q %q", code, out, errs)
	}
}

const TESTDATA = "../../testdata/internal/cli"

func TestHelpJSONListsEveryCommandAndExitCodes(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("help", "--json")
	if code != ExitOK || errs != "" {
		t.Fatalf("exit %d stderr %q", code, errs)
	}
	var got struct {
		Commands  []struct{ Name, Group, Description, Usage, Example string }
		ExitCodes map[string]string `json:"exit_codes"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("not JSON: %v\n%s", err, out)
	}
	if len(got.Commands) != len(commandTable) {
		t.Fatalf("%d commands, want %d", len(got.Commands), len(commandTable))
	}
	for i, e := range commandTable {
		c := got.Commands[i]
		if c.Name != e.Name || c.Group != e.Group || c.Description != e.Desc || c.Usage != e.Usage || c.Example != e.Example {
			t.Errorf("entry %d differs: %+v vs %+v", i, c, e)
		}
	}
	for _, k := range []string{"0", "1", "2", "3"} {
		if got.ExitCodes[k] == "" {
			t.Errorf("exit code %s missing", k)
		}
	}
}
