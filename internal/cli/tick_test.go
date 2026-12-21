package cli

import (
	"encoding/json"
	"testing"
)

func TestTickJSON(t *testing.T) {
	h := newHarness(t)
	check := func(launched int) {
		t.Helper()
		code, out, errs := h.run("tick", "--json")
		if code != ExitOK {
			t.Fatalf("tick --json: %d %q", code, errs)
		}
		var got struct {
			Launched  []map[string]any `json:"launched"`
			Delivered *int             `json:"delivered"`
		}
		if err := json.Unmarshal([]byte(out), &got); err != nil {
			t.Fatalf("not one JSON object: %v %q", err, out)
		}
		if got.Launched == nil || len(got.Launched) != launched || got.Delivered == nil {
			t.Fatalf("payload %q", out)
		}
	}
	check(0)
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatalf("role: %d %q", code, errs)
	}
	check(0)
}
