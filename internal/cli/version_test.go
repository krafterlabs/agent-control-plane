package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"acp/internal/buildinfo"
)

func TestVersionJSONAndUsage(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("version")
	if code != ExitOK || errs != "" || !strings.HasPrefix(out, "acp ") {
		t.Fatalf("version: %d %q %q", code, out, errs)
	}
	code, out, errs = h.run("--version")
	if code != ExitOK || errs != "" || !strings.HasPrefix(out, "acp ") {
		t.Fatalf("--version: %d %q %q", code, out, errs)
	}
	code, out, errs = h.run("version", "--json")
	if code != ExitOK || errs != "" {
		t.Fatalf("version --json: %d %q %q", code, out, errs)
	}
	var got buildinfo.Info
	if err := json.Unmarshal([]byte(out), &got); err != nil || got.Version == "" || got.OS == "" || got.Arch == "" || got.GoVersion == "" {
		t.Fatalf("bad version json: %v %+v", err, got)
	}
	if code, _, errs := h.run("version", "extra"); code != ExitUsage || !strings.Contains(errs, "usage: acp version") {
		t.Fatalf("extra arg: %d %q", code, errs)
	}
}
