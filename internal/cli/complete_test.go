package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"acp/internal/constants"
)

func testCompleteSource() completeSource {
	return completeSource{
		tickets: func() []string { return []string{"Update docs", "Fix login"} },
		roles:   func() []string { return []string{"implementer", "writer"} },
	}
}

func TestCompleteWords(t *testing.T) {
	cases := []struct {
		name  string
		words []string
		want  []string
		not   []string
	}{
		{"command prefix", []string{"cl"}, []string{"close"}, []string{"config", "hook", constants.COMPLETION_HIDDEN_COMMAND}},
		{"every command", []string{""}, []string{"launch", "status", "completion"}, []string{"hook", constants.COMPLETION_HIDDEN_COMMAND}},
		{"flags come from the command", []string{"close", "--"}, []string{"--failed", "--dropped", "--json"}, []string{"--wait"}},
		{"flag prefix", []string{"launch", "--wa"}, []string{"--wait"}, []string{"--json"}},
		{"alias uses its command", []string{"pick", "--pre"}, []string{"--preview"}, nil},
		{"ticket names", []string{"close", ""}, []string{"Update docs", "Fix login"}, nil},
		{"ticket prefix", []string{"send", "Up"}, []string{"Update docs"}, []string{"Fix login"}},
		{"ticket after flags", []string{"report", "--json", ""}, []string{"Update docs"}, nil},
		{"roles for launch", []string{"launch", ""}, []string{"implementer", "writer"}, nil},
		{"launch takes one role", []string{"launch", "writer", ""}, nil, []string{"implementer"}},
		{"session roles", []string{"role", ""}, []string{"worker", "orchestrator"}, nil},
		{"config subcommands", []string{"config", "s"}, []string{"show", "set"}, []string{"edit"}},
		{"roles subcommands", []string{"roles", ""}, []string{"list", "add", "edit", "path"}, nil},
		{"role name after roles edit", []string{"roles", "edit", ""}, []string{"implementer"}, nil},
		{"shells", []string{"completion", ""}, []string{"bash", "zsh", "fish"}, nil},
		{"help takes a command", []string{"help", "do"}, []string{"doctor"}, nil},
		{"version takes no words", []string{"version", ""}, nil, nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := completeWords(c.words, testCompleteSource())
			for _, w := range c.want {
				if !slices.Contains(got, w) {
					t.Errorf("%v: missing %q in %v", c.words, w, got)
				}
			}
			for _, w := range c.not {
				if slices.Contains(got, w) {
					t.Errorf("%v: unexpected %q in %v", c.words, w, got)
				}
			}
			if c.want == nil && c.not == nil && len(got) != 0 {
				t.Errorf("%v: want nothing, got %v", c.words, got)
			}
		})
	}
}

func TestEveryCommandWithJSONCompletesTheFlag(t *testing.T) {
	for _, e := range commandTable {
		if e.Group == "" || !strings.Contains(e.Usage, "--json") {
			continue
		}
		if !slices.Contains(commandFlags(e.Name), "--json") {
			t.Errorf("%s documents --json but completion does not offer it: %v", e.Name, commandFlags(e.Name))
		}
	}
}

func TestCompleteCommandPrintsOneCandidatePerLine(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run(constants.COMPLETION_HIDDEN_COMMAND, "comp")
	if code != ExitOK || strings.TrimSpace(out) != "completion" {
		t.Fatalf("%d out %q err %q", code, out, errs)
	}
	if code, out, _ := h.run("help"); code != ExitOK || strings.Contains(out, constants.COMPLETION_HIDDEN_COMMAND) {
		t.Fatalf("the completion helper must not be listed in help:\n%s", out)
	}
}

func TestCompletionScriptsAskTheBinary(t *testing.T) {
	for _, sh := range []string{"bash", "zsh", "fish"} {
		s, ok := completionScript(sh)
		if !ok || !strings.Contains(s, "acp "+constants.COMPLETION_HIDDEN_COMMAND) {
			t.Errorf("%s script does not call acp %s:\n%s", sh, constants.COMPLETION_HIDDEN_COMMAND, s)
		}
	}
}

func TestBashCompletionQuotesNamesWithSpaces(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("bash not installed")
	}
	script, _ := completionScript("bash")
	dir := t.TempDir()
	file := filepath.Join(dir, "acp.bash")
	if err := os.WriteFile(file, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	prog := `acp() { printf '%s\n' "$@" >"$ARGS"; printf 'Update docs\nFix\n'; }
source "$SCRIPT"
COMP_WORDS=(acp close "")
COMP_CWORD=2
_acp
printf '%s\n' "${COMPREPLY[@]}"`
	cmd := exec.Command(bash, "--norc", "--noprofile", "-c", prog)
	cmd.Env = append(os.Environ(), "SCRIPT="+file, "ARGS="+filepath.Join(dir, "args"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if got := strings.Fields(strings.ReplaceAll(string(out), `\ `, "_")); !slices.Equal(got, []string{"Update_docs", "Fix"}) {
		t.Fatalf("COMPREPLY %q", out)
	}
	args, _ := os.ReadFile(filepath.Join(dir, "args"))
	if string(args) != constants.COMPLETION_HIDDEN_COMMAND+"\nclose\n\n" {
		t.Fatalf("the script passed %q, want the helper, the words and the empty current word", args)
	}
}

func TestZshCompletionRegistersBeforeAndAfterCompinit(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}
	script, _ := completionScript("zsh")
	file := filepath.Join(t.TempDir(), "acp.zsh")
	if err := os.WriteFile(file, []byte(script), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, prog := range map[string]string{
		"sourced before compinit": `source "$SCRIPT"; print -r -- $_comps[acp]`,
		"sourced after compinit":  `autoload -Uz compinit; compinit -u -D; source "$SCRIPT"; print -r -- $_comps[acp]`,
	} {
		cmd := exec.Command(zsh, "-f", "-c", prog)
		cmd.Env = append(os.Environ(), "SCRIPT="+file, "HOME="+t.TempDir(), "ZDOTDIR="+t.TempDir())
		out, err := cmd.CombinedOutput()
		if err != nil || strings.TrimSpace(string(out)) != "_acp" {
			t.Errorf("%s: %v %q", name, err, out)
		}
	}
}

func TestCompletionNeverOffersAliases(t *testing.T) {
	for _, words := range [][]string{{""}, {"p"}, {"q"}, {"help", ""}, {"help", "p"}} {
		got := completeWords(words, testCompleteSource())
		for alias := range constants.CLI_ALIASES {
			if slices.Contains(got, alias) {
				t.Errorf("%q offers alias %q", words, alias)
			}
		}
	}
}
