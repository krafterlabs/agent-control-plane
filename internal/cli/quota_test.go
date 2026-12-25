package cli

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestQuotaAndStateReportTheSameQuotaRows(t *testing.T) {
	h, home, _ := quotaHarness(t, func(string, []string) ([]byte, error) { return nil, nil })
	claudeCache(t, home, time.Now().Add(-time.Minute), 62, 57)
	code, out, errs := h.run("quota", "--json")
	if code != ExitOK {
		t.Fatal(errs)
	}
	var quota []map[string]any
	if err := json.Unmarshal([]byte(out), &quota); err != nil {
		t.Fatal(err)
	}
	code, out, errs = h.run("state", "--json")
	if code != ExitOK {
		t.Fatal(errs)
	}
	var state struct {
		Quota []map[string]any `json:"quota"`
	}
	if err := json.Unmarshal([]byte(out), &state); err != nil {
		t.Fatal(err)
	}
	if len(quota) != 2 || !reflect.DeepEqual(quota, state.Quota) {
		t.Fatalf("quota %v\nstate %v", quota, state.Quota)
	}
}
