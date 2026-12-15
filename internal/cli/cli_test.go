package cli

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"acp/internal/config"
	"acp/internal/tui"
)

func FuzzParseScores(f *testing.F) {
	f.Add("scope=2:two files")
	f.Add("impact=x")
	f.Add("=:")
	f.Fuzz(func(t *testing.T, in string) {
		sc, err := parseScores([]string{in})
		if err == nil && sc.Reasons == nil {
			t.Fatal("nil reasons")
		}
	})
}

func TestColorOnlyOnTerminals(t *testing.T) {
	var buf bytes.Buffer
	io := IO{Out: &buf, Getenv: func(string) string { return "" }}
	if th := io.theme(); !th.NoColor {
		t.Fatal("a buffer must never be colored")
	}
	if got := stateWord(io.theme(), "failed", 5); got != "FAIL " {
		t.Fatalf("plain state word %q", got)
	}

	on := tui.Theme{Dark: true}
	if stateWord(on, "failed", 5) == stateWord(on, "running", 5) || !strings.Contains(stateWord(on, "failed", 5), "\x1b[") {
		t.Fatal("colored state words must differ by state")
	}
	null, _ := os.Open(os.DevNull)
	defer null.Close()
	if isTerminal(null) {
		t.Fatal("/dev/null is not a terminal")
	}
}

func TestSeverityAgreesWithTheRouterAtTheCeiling(t *testing.T) {
	p := config.Provider{QuotaCeilingPct: 80}
	for used := 78; used <= 82; used++ {
		if got := tui.Severity(used, p.QuotaCeilingPct) == "FAIL"; got != p.AtCeiling(used) {
			t.Errorf("used %d: dashboard red=%v, router skips=%v", used, got, p.AtCeiling(used))
		}
	}
}

func TestNoColorOnLimitedTerminals(t *testing.T) {
	for _, term := range []string{"dumb", "linux"} {
		var buf bytes.Buffer
		i := IO{Out: &buf, Getenv: func(k string) string {
			if k == "TERM" {
				return term
			}
			return ""
		}}
		if !i.theme().NoColor {
			t.Errorf("TERM=%s must disable color", term)
		}
	}
}

func TestVersionCommand(t *testing.T) {
	var out, errb bytes.Buffer
	for _, arg := range []string{"version", "--version"} {
		out.Reset()
		if code := Run([]string{arg}, IO{Out: &out, Err: &errb, Getenv: func(string) string { return "" }}); code != ExitOK || !strings.HasPrefix(out.String(), "acp ") {
			t.Fatalf("%s: code %d output %q", arg, code, out.String())
		}
	}
}
