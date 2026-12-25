package codex

import (
	"os"
	"path/filepath"
	"testing"
)

const ID = "01a2ae92-6df9-7ae0-b515-1541923d403d"

func TestSessionIsResumedOnlyWithAValidIDAndAnExistingTranscript(t *testing.T) {
	dir := t.TempDir()
	rollout := filepath.Join(dir, "rollout.jsonl")
	if err := os.WriteFile(rollout, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := LoadSession(dir, "t1"); ok {
		t.Fatal("resumed a ticket that never ran")
	}
	for name, payload := range map[string]string{
		"not json":      `nope`,
		"flag as id":    `{"session_id":"--last","transcript_path":"` + rollout + `"}`,
		"newline":       `{"session_id":"` + ID + `\n--yolo","transcript_path":"` + rollout + `"}`,
		"no transcript": `{"session_id":"` + ID + `"}`,
	} {
		if err := SaveSession(dir, "t1", []byte(payload)); err == nil {
			t.Errorf("%s: saved", name)
		}
	}
	if err := SaveSession(dir, "t1", []byte(`{"session_id":"`+ID+`","transcript_path":"`+rollout+`"}`)); err != nil {
		t.Fatal(err)
	}
	if got, ok := LoadSession(dir, "t1"); !ok || got != ID {
		t.Fatalf("%q %v", got, ok)
	}
	os.Remove(rollout)
	if _, ok := LoadSession(dir, "t1"); ok {
		t.Fatal("resumed a session whose transcript is gone")
	}
}
