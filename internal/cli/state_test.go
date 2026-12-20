package cli

import (
	"context"
	"encoding/json"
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
			Ceiling  *int   `json:"ceiling_pct"`
		} `json:"quota"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatal(err)
	}
	byProvider := map[string]*int{}
	for _, q := range got.Quota {
		byProvider[q.Provider] = q.Ceiling
	}
	if c := byProvider["claude"]; c == nil || *c != 90 {
		t.Fatalf("claude ceiling %v in %s", c, out)
	}
	if c, ok := byProvider["unlisted"]; !ok || c != nil {
		t.Fatalf("a provider with no ceiling must omit the field: %v in %s", c, out)
	}
}
