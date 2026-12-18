package usage

import (
	"os"
	"path/filepath"
	"testing"

	"acp/internal/types"
)

func TestClaudeSessionSumsOneSessionAndCountsAMessageOnce(t *testing.T) {
	dir := t.TempDir()
	proj := filepath.Join(dir, "projects", "-home-x")
	if err := os.MkdirAll(proj, 0o700); err != nil {
		t.Fatal(err)
	}
	mine := `{"sessionId":"s1","requestId":"r1","message":{"id":"m1","model":"claude-sonnet-5-5","usage":{"input_tokens":2,"output_tokens":10,"cache_creation_input_tokens":100,"cache_read_input_tokens":50}}}` + "\n" +
		`{"sessionId":"s1","requestId":"r1","message":{"id":"m1","model":"claude-sonnet-5-5","usage":{"input_tokens":2,"output_tokens":10,"cache_creation_input_tokens":100,"cache_read_input_tokens":50}}}` + "\n" +
		`{"sessionId":"s1","requestId":"r2","message":{"id":"m2","model":"claude-opus-5-5","usage":{"input_tokens":1,"output_tokens":5}}}` + "\n" +
		`not json` + "\n"
	other := `{"sessionId":"s2","requestId":"r9","message":{"id":"m9","model":"claude-sonnet-5-5","usage":{"input_tokens":999}}}` + "\n"
	if err := os.WriteFile(filepath.Join(proj, "s1.jsonl"), []byte(mine), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proj, "s2.jsonl"), []byte(other), 0o600); err != nil {
		t.Fatal(err)
	}
	got, model, found := ClaudeSession(dir, "s1")
	want := types.UsageSplit{Input: 3, Output: 15, CacheWrite: 100, CacheRead: 50}
	if !found || got != want || model != "claude-opus-5-5" {
		t.Fatalf("got %+v %q %v", got, model, found)
	}
	if _, _, found := ClaudeSession(dir, "nope"); found {
		t.Error("an unknown session must not be found")
	}
	if _, _, found := ClaudeSession(dir, "../s1"); found {
		t.Error("a session id with a path must be refused")
	}
}
