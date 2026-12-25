package quota

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"acp/internal/config"
	"acp/internal/store"
)

func TestRefreshStoresAGrokReadingForTheProviderThatAsksForIt(t *testing.T) {
	old := Command
	t.Cleanup(func() { Command = old })
	calls := 0
	Command = func(context.Context, string, string, ...string) ([]byte, error) {
		calls++
		reset := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
		return []byte(`{"status":"ok","period":"weekly","usedPercent":40,"resetsAt":"` + reset + `"}`), nil
	}
	state := t.TempDir()
	if err := os.MkdirAll(filepath.Join(state, "quota"), 0o700); err != nil {
		t.Fatal(err)
	}
	st, err := store.Open(context.Background(), filepath.Join(state, "acp.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	off := false
	providers := map[string]config.Provider{"g": {Adapter: "generic", QuotaSource: "grok"}, "idle": {Adapter: "codex", Enabled: &off}}
	env := func(string) string { return state }
	Refresh(context.Background(), st, state, providers, env, false)
	Refresh(context.Background(), st, state, providers, env, false)
	var rows []store.QuotaRow
	if err := st.View(context.Background(), func(tx *store.Tx) (err error) { rows, err = tx.Quotas(time.Now()); return }); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || len(rows) != 1 || rows[0].Provider != "g" || rows[0].Percent != 40 {
		t.Fatalf("calls=%d rows=%+v", calls, rows)
	}
}
