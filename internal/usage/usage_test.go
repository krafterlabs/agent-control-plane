package usage

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"acp/internal/config"
	"acp/internal/constants"
)

func TestCollectOptInAndParsers(t *testing.T) {
	home := t.TempDir()
	now := time.Now()
	if got := Collect(home, "", config.UsageConfig{Enabled: false}, now); got != nil {
		t.Fatalf("disabled collector must return nil: %+v", got)
	}
	cdir := filepath.Join(home, ".claude", "projects", "proj")
	os.MkdirAll(cdir, 0o755)
	cfile := filepath.Join(cdir, "sess.jsonl")
	os.WriteFile(cfile, []byte("{\"message\":{\"usage\":{\"input_tokens\":1000,\"output_tokens\":500,\"cache_read_input_tokens\":500}}}\n{\"usage\":{\"input_tokens\":500}}\n"), 0o600)
	old := filepath.Join(cdir, "old.jsonl")
	os.WriteFile(old, []byte("{\"usage\":{\"input_tokens\":99999}}\n"), 0o600)
	staleTime := now.Add(-48 * time.Hour)
	os.Chtimes(old, staleTime, staleTime)

	gdir := filepath.Join(home, ".gemini", "tmp", "chats")
	os.MkdirAll(gdir, 0o755)
	os.WriteFile(filepath.Join(gdir, "chat.json"), []byte(`{"messages":[{"usageMetadata":{"promptTokenCount":300,"candidatesTokenCount":200}},{"tokens":{"total":100}}]}`), 0o600)

	cfg := config.UsageConfig{
		Enabled: true,
		Providers: map[string]config.UsageProvider{
			"claude": {WindowTokens: 5000},
			"gemini": {WindowTokens: 0},
		},
	}
	got := Collect(home, "", cfg, now)
	if len(got) != 2 {
		t.Fatalf("got %d readings: %+v", len(got), got)
	}
	if got[0].Provider != "claude" || got[0].Tokens != 2500 || !got[0].Known || got[0].Percent != 50 {
		t.Fatalf("claude reading mismatch: %+v", got[0])
	}
	if got[1].Provider != "gemini" || got[1].Tokens != 600 || got[1].Known {
		t.Fatalf("gemini reading mismatch: %+v", got[1])
	}
}

func TestClaudeCountsOnlyRecentLinesOnceByMessageID(t *testing.T) {
	home := t.TempDir()
	now := time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC)
	dir := filepath.Join(home, ".claude", "projects", "p")
	os.MkdirAll(dir, 0o755)
	recent := now.Add(-time.Hour).Format(time.RFC3339)
	old := now.Add(-72 * time.Hour).Format(time.RFC3339)
	lines := `{"timestamp":"` + old + `","requestId":"r0","message":{"id":"m0","usage":{"input_tokens":9000}}}` + "\n" +
		`{"timestamp":"` + recent + `","requestId":"r1","message":{"id":"m1","usage":{"input_tokens":100}}}` + "\n" +
		`{"timestamp":"` + recent + `","requestId":"r1","message":{"id":"m1","usage":{"input_tokens":100}}}` + "\n" +
		`{"timestamp":"` + recent + `","requestId":"r2","message":{"id":"m2","usage":{"input_tokens":50}}}` + "\n"
	os.WriteFile(filepath.Join(dir, "s.jsonl"), []byte(lines), 0o600)
	got := Collect(home, "", config.UsageConfig{Enabled: true}, now)
	if got[0].Tokens != 150 {
		t.Fatalf("tokens = %d, want 150 (old line skipped, duplicate counted once)", got[0].Tokens)
	}
}

func TestLongLinesAreSkippedNotFatal(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".claude", "projects", "p")
	os.MkdirAll(dir, 0o755)
	long := `{"usage":{"input_tokens":1},"pad":"` + string(make([]byte, 5<<20)) + `"}` + "\n"
	body := `{"usage":{"input_tokens":7}}` + "\n" + long + `{"usage":{"input_tokens":5}}` + "\n"
	os.WriteFile(filepath.Join(dir, "s.jsonl"), []byte(body), 0o600)
	got := Collect(home, "", config.UsageConfig{Enabled: true}, time.Now())
	if got[0].Tokens != 12 {
		t.Fatalf("tokens = %d, want 12 (long line skipped, later lines kept)", got[0].Tokens)
	}
}

func TestOversizedGeminiFilesAreSkipped(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".gemini", "tmp", "chats")
	os.MkdirAll(dir, 0o755)
	big := make([]byte, constants.USAGE_GEMINI_MAX_FILE+1)
	copy(big, `{"messages":[{"tokens":{"total":5}}]}`)
	os.WriteFile(filepath.Join(dir, "big.json"), big, 0o600)
	os.WriteFile(filepath.Join(dir, "ok.json"), []byte(`{"messages":[{"tokens":{"total":3}}]}`), 0o600)
	got := Collect(home, "", config.UsageConfig{Enabled: true}, time.Now())
	if got[1].Tokens != 3 {
		t.Fatalf("gemini tokens = %d, want 3", got[1].Tokens)
	}
}

func TestGeminiMessagesOlderThanTheWindowAreNotCounted(t *testing.T) {
	now := time.Now()
	old, recent := now.Add(-48*time.Hour).Format(time.RFC3339), now.Add(-time.Hour).Format(time.RFC3339)
	for name, body := range map[string]string{
		"chat.json": `{"messages":[{"timestamp":"` + old + `","tokens":{"total":900}},{"timestamp":"` + recent + `","tokens":{"total":5}},{"tokens":{"total":2}}]}`,
		"chat.jsonl": `{"timestamp":"` + old + `","usageMetadata":{"totalTokenCount":900}}` + "\n" +
			`{"timestamp":"` + recent + `","usageMetadata":{"totalTokenCount":7}}` + "\n",
	} {
		home := t.TempDir()
		dir := filepath.Join(home, ".gemini", "tmp", "chats")
		os.MkdirAll(dir, 0o755)
		os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600)
		if got := Collect(home, "", config.UsageConfig{Enabled: true}, now)[1].Tokens; got != 7 {
			t.Errorf("%s: gemini tokens = %d, want 7", name, got)
		}
	}
}

func TestGeminiChatFilesCountEachMessageOnce(t *testing.T) {
	now := time.Now()
	stamp := now.Add(-time.Hour).Format(time.RFC3339Nano)
	reply := `{"id":"m1","timestamp":"` + stamp + `","type":"gemini","content":"x","tokens":{"input":10,"output":5,"cached":0,"total":15},"model":"m"}`
	body := `{"sessionId":"s","startTime":"` + stamp + `"}` + "\n" +
		`{"id":"u1","timestamp":"` + stamp + `","type":"user","content":"hi"}` + "\n" +
		reply + "\n" + reply + "\n" + `{"$set":{"lastUpdated":"` + stamp + `"}}` + "\n"
	home := t.TempDir()
	dir := filepath.Join(home, ".gemini", "tmp", "p", "chats")
	os.MkdirAll(dir, 0o755)
	os.WriteFile(filepath.Join(dir, "session-1.jsonl"), []byte(body), 0o600)
	if got := Collect(home, "", config.UsageConfig{Enabled: true}, now)[1].Tokens; got != 15 {
		t.Fatalf("gemini tokens = %d, want 15", got)
	}
}

func TestCollectReadsTheClaudeConfigDir(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "projects", "p"), 0o755)
	os.WriteFile(filepath.Join(dir, "projects", "p", "s.jsonl"), []byte("{\"usage\":{\"input_tokens\":7}}\n"), 0o600)
	got := Collect(t.TempDir(), dir, config.UsageConfig{Enabled: true}, time.Now())
	if got[0].Tokens != 7 {
		t.Fatalf("%+v", got)
	}
}
