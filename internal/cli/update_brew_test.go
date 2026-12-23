package cli

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func init() { brewPrefixes = nil }

func TestUpdateGoesThroughHomebrewWhenItManagesACP(t *testing.T) {
	h := newHarness(t)
	target, _ := fakeRelease(t, h)
	prefix := t.TempDir()
	if err := os.MkdirAll(filepath.Join(prefix, "Cellar", "acp"), 0o755); err != nil {
		t.Fatal(err)
	}
	var calls []string
	var failOn string
	oldRun, oldPrefixes := brewRun, brewPrefixes
	brewPrefixes = []string{filepath.Join(prefix, "absent"), prefix}
	brewRun = func(bin string, _ IO, args ...string) error {
		calls = append(calls, bin+" "+strings.Join(args, " "))
		if args[0] == failOn {
			return errors.New("boom")
		}
		return nil
	}
	t.Cleanup(func() { brewRun, brewPrefixes = oldRun, oldPrefixes })

	brew := filepath.Join(prefix, "bin", "brew")
	want := []string{brew + " update", brew + " upgrade krafterlabs/tap/acp"}
	if code, out, errs := h.run("update"); code != ExitOK || !strings.Contains(out, "Homebrew") {
		t.Fatalf("update: %d %q %q", code, out, errs)
	}
	if !slices.Equal(calls, want) {
		t.Fatalf("calls %v want %v", calls, want)
	}
	if b, _ := os.ReadFile(target); string(b) != "old" {
		t.Fatalf("update wrote over a binary Homebrew manages: %q", b)
	}
	failOn = "upgrade"
	if code, _, errs := h.run("update"); code != ExitError || !strings.Contains(errs, "boom") {
		t.Fatalf("failed upgrade: %d %q", code, errs)
	}
}
