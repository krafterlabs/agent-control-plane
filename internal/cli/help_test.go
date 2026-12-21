package cli

import (
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"acp/internal/constants"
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

func TestEveryCommandKeepsTheAgentContract(t *testing.T) {
	forPeople := map[string]bool{"tui": true, "completion": true}
	for _, e := range commandTable {
		if e.Group == "" {
			continue
		}
		t.Run(e.Name, func(t *testing.T) {
			h := newHarness(t)
			if code, _, errs := h.run(e.Name, "-h"); code != ExitOK {
				t.Fatalf("-h: %d %q", code, errs)
			}
			if code, _, errs := h.run(e.Name, "--bogus"); code != ExitUsage {
				t.Fatalf("unknown flag: %d %q", code, errs)
			}
			supported := slices.ContainsFunc(commandFlagSet(e.Name), func(f *flag.Flag) bool { return f.Name == "json" })
			if supported == forPeople[e.Name] {
				t.Fatalf("--json supported = %v", supported)
			}
			if !supported {
				return
			}
			code, out, errs := h.run(e.Name, "--json", "--bogus")
			var objects []map[string]any
			for _, line := range strings.Split(out+errs, "\n") {
				if strings.HasPrefix(line, "{") {
					var m map[string]any
					if err := json.Unmarshal([]byte(line), &m); err != nil {
						t.Fatalf("bad JSON %q: %v", line, err)
					}
					objects = append(objects, m)
				}
			}
			if code != ExitUsage || out != "" || len(objects) != 1 {
				t.Fatalf("exit %d stdout %q stderr %q", code, out, errs)
			}
			if m := objects[0]; m["error"] == "" || m["exit_code"] != float64(ExitUsage) || m["kind"] != "usage" {
				t.Fatalf("payload %v", m)
			}
		})
	}
}

func TestHelpJSONListsEachCommandsFlags(t *testing.T) {
	h := newHarness(t)
	_, out, _ := h.run("help", "--json")
	var got struct {
		Commands []struct {
			Name    string
			Aliases []string
			Flags   []struct{ Name, Type, Default, Usage string }
		}
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	for _, c := range got.Commands {
		if len(c.Flags) != len(commandFlagSet(c.Name)) {
			t.Errorf("%s lists %d flags, want %d", c.Name, len(c.Flags), len(commandFlagSet(c.Name)))
		}
		for _, f := range c.Flags {
			switch c.Name + " " + f.Name {
			case "watch interval":
				if f.Type != "value" || f.Default != constants.WATCH_INTERVAL_DEFAULT.String() || f.Usage == "" {
					t.Errorf("watch interval: %+v", f)
				}
			case "tick json":
				if f.Type != "bool" || f.Default != "false" || f.Usage == "" {
					t.Errorf("tick json: %+v", f)
				}
			}
		}
		if c.Name == "launch" && !slices.Equal(c.Aliases, []string{"pick"}) {
			t.Errorf("launch aliases %v", c.Aliases)
		}
	}
}

func TestAliasesAreOneLineUnderTheirCommand(t *testing.T) {
	h := newHarness(t)
	_, out, _ := h.run("help")
	for alias, cmd := range map[string]string{"pick": "launch", "queue": "status"} {
		if n := strings.Count(out, "alias: "+alias); n != 1 || strings.Contains(out, "(alias") {
			t.Errorf("alias %q listed %d times:\n%s", alias, n, out)
		}
		lines := strings.Split(out, "\n")
		i := slices.IndexFunc(lines, func(l string) bool { return strings.TrimSpace(l) == "alias: "+alias })
		if i < 1 || !strings.HasPrefix(strings.TrimSpace(lines[i-1]), cmd) {
			t.Errorf("no alias line for %s under %s:\n%s", alias, cmd, out)
		}
	}
	if strings.Contains(out, "--version") {
		t.Errorf("flag spelling listed as an alias:\n%s", out)
	}
	if !strings.Contains(out, "\nFrozen:\n  tui ") {
		t.Errorf("tui is not under Frozen:\n%s", out)
	}
}
