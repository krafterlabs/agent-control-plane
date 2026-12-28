package cli

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
)

func TestStateJSONQuotaCarriesTheProviderCeiling(t *testing.T) {
	h := newHarness(t)
	st := ledger(t, h)
	now := time.Now()
	err := st.Tx(context.Background(), func(tx *store.Tx) error {
		if err := tx.PutQuota("claude", constants.QUOTA_POOL_SEVEN_DAY, 76, now, now.Add(time.Hour)); err != nil {
			return err
		}
		return tx.PutQuota("unlisted", constants.QUOTA_POOL_SEVEN_DAY, 10, now, now.Add(time.Hour))
	})
	if err != nil {
		t.Fatal(err)
	}
	code, out, errs := h.run("state", "--json")
	if code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
	var got struct {
		Quota []struct {
			Provider string `json:"provider"`
			Source   string `json:"source"`
			Resets   string `json:"expires_at"`
			Ceiling  *int   `json:"ceiling_pct"`
		} `json:"quota"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	byProvider := map[string]*int{}
	for _, q := range got.Quota {
		byProvider[q.Provider] = q.Ceiling
		if q.Source != "tool" || q.Resets == "" {
			t.Errorf("want source tool and a reset time: %s", out)
		}
	}
	if _, listed, _ := h.run("quota", "--json"); !strings.Contains(listed, `"source": "tool"`) && !strings.Contains(listed, `"source":"tool"`) {
		t.Errorf("acp quota --json lacks the source: %s", listed)
	}
	if c := byProvider["claude"]; c == nil || *c != 90 {
		t.Fatalf("claude ceiling %v in %s", c, out)
	}
	if c, ok := byProvider["unlisted"]; !ok || c != nil {
		t.Fatalf("a provider with no ceiling must omit the field: %v in %s", c, out)
	}
}

func stateTicket(t *testing.T, h *harness, id string) map[string]any {
	t.Helper()
	code, out, errs := h.run("state", "--json")
	if code != ExitOK {
		t.Fatalf("%d %q", code, errs)
	}
	var got struct {
		Tickets []map[string]any `json:"tickets"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	for _, tk := range got.Tickets {
		if tk["id"] == id {
			return tk
		}
	}
	t.Fatalf("ticket %s not in %s", id, out)
	return nil
}

func TestStateJSONTicketCarriesStartAndEndTimes(t *testing.T) {
	h := newHarness(t)
	h.run("role", "orchestrator")
	tk := launchNamed(t, h, "parser")
	running := stateTicket(t, h, tk.ID)
	started, ok := running["started_at"].(string)
	if !ok {
		t.Fatalf("a launched ticket needs started_at: %v", running)
	}
	if _, err := time.Parse(time.RFC3339, started); err != nil {
		t.Fatalf("started_at %q: %v", started, err)
	}
	if _, ok := running["ended_at"]; ok {
		t.Fatalf("a running ticket must not have ended_at: %v", running)
	}
	if code, out, errs := h.run("close", tk.ID, "--dropped", "--reason", "test"); code != ExitOK {
		t.Fatalf("close %d %q %q", code, out, errs)
	}
	closed := stateTicket(t, h, tk.ID)
	ended, ok := closed["ended_at"].(string)
	if !ok {
		t.Fatalf("a closed ticket needs ended_at: %v", closed)
	}
	if _, err := time.Parse(time.RFC3339, ended); err != nil {
		t.Fatalf("ended_at %q: %v", ended, err)
	}
	if closed["started_at"] != started {
		t.Fatalf("started_at changed on close: %v then %v", started, closed["started_at"])
	}
}

func TestDoctorChecksTmuxOnlyForTheTmuxBackend(t *testing.T) {
	h := newHarness(t)
	t.Setenv("PATH", t.TempDir())
	_, out, _ := h.run("doctor")
	if strings.Contains(out, "tmux binary") {
		t.Fatalf("the fake backend needs no tmux: %q", out)
	}
	if strings.Contains(out, "rtk") {
		t.Fatalf("doctor still asks for rtk: %q", out)
	}
}
