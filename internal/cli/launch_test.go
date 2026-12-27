package cli

import (
	"io"
	"slices"
	"testing"
	"time"
)

func TestParseLaunchRefusesFlagsThatDoNotGoTogether(t *testing.T) {
	quiet := IO{Out: io.Discard, Err: io.Discard, Getenv: func(string) string { return "" }}
	for _, args := range [][]string{
		{"implementer", "--text", "x", "--wait", "--preview"},
		{"implementer", "--text", "x", "--timeout", "1m"},
		{"implementer", "--text", "x", "--read-only", "--paths", "a"},
		{"implementer", "--text", "x", "--brief", "f"},
		{"implementer", "--text", "x", "--every", "1h"},
		{"implementer", "--text", "x", "--review", "t", "--paths", "a"},
		{},
	} {
		if _, code, err := parseLaunch(args, quiet); code != ExitUsage || err == nil {
			t.Errorf("%v: code=%d err=%v", args, code, err)
		}
	}
}

func TestParseLaunchCarriesTheRequest(t *testing.T) {
	quiet := IO{Out: io.Discard, Err: io.Discard, Getenv: func(string) string { return "" }}
	o, code, err := parseLaunch([]string{"implementer/test", "high", "--text", "do it", "--paths", "a, b", "--after", "one", "--allow", "codex", "--wait", "--timeout", "2m", "--json"}, quiet)
	if err != nil || code != ExitOK {
		t.Fatal(code, err)
	}
	b := o.brief
	if b.Role != "implementer" || b.Kind != "test" || b.Text != "do it" || len(b.Scope.Paths) != 2 || len(b.After) != 1 || !slices.Contains(b.Allow, "codex") || !o.wait || !o.asJSON || o.timeout != 2*time.Minute {
		t.Fatalf("%+v %+v", o, b)
	}
}
