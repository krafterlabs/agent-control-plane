package usage

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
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
	got, found := ClaudeSession(dir, "s1")
	want := map[string]types.UsageSplit{"claude-sonnet-5-5": {Input: 2, Output: 10, CacheWrite: 100, CacheRead: 50}, "claude-opus-5-5": {Input: 1, Output: 5}}
	if !found || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v %v", got, found)
	}
	if _, found := ClaudeSession(dir, "nope"); found {
		t.Error("an unknown session must not be found")
	}
	if _, found := ClaudeSession(dir, "../s1"); found {
		t.Error("a session id with a path must be refused")
	}
}

func TestTicketModelsIncludesSubagentsAndRereadsOnlyWhatChanged(t *testing.T) {
	dir := t.TempDir()
	cache := filepath.Join(t.TempDir(), "cost.json")
	main := filepath.Join(dir, "projects", "-w", "t1.jsonl")
	sub := filepath.Join(dir, "projects", "-w", "t1", "subagents", "agent-a.jsonl")
	line := func(id string, out int) string {
		return fmt.Sprintf(`{"sessionId":"t1","requestId":"%s","message":{"id":"%s","model":"m","usage":{"output_tokens":%d}}}`+"\n", id, id, out)
	}
	for path, body := range map[string]string{main: line("a", 1), sub: line("b", 2)} {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func() int64 { return TicketModels(dir, cache, []string{"t1", "missing"})["t1"]["m"].Output }
	if got := read(); got != 3 {
		t.Fatalf("first read %d", got)
	}
	if info, err := os.Stat(cache); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("cache: %v %v", info, err)
	}
	stamp, _ := os.Stat(main)
	if err := os.WriteFile(main, []byte(line("a", 9)), 0o600); err != nil {
		t.Fatal(err)
	}
	os.Chtimes(main, stamp.ModTime(), stamp.ModTime())
	if got := read(); got != 3 {
		t.Fatalf("an unchanged file was read again: %d", got)
	}
	if err := os.WriteFile(main, []byte(line("a", 9)+line("c", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	if got := read(); got != 12 {
		t.Fatalf("a grown file was not read again: %d", got)
	}
}
