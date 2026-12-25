package codex

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"acp/internal/utils"
)

func SaveSession(dir, ticketID string, payload []byte) error {
	var in struct {
		ID         string `json:"session_id"`
		Transcript string `json:"transcript_path"`
	}
	if err := json.Unmarshal(payload, &in); err != nil {
		return err
	}
	if !sessionUUID.MatchString(in.ID) || in.Transcript == "" || strings.ContainsAny(in.Transcript, "\n\r") {
		return errors.New("codex: the hook payload names no resumable session")
	}
	return utils.WriteFileAtomic(sessionPath(dir, ticketID), []byte(in.ID+"\n"+in.Transcript), 0o600, 0o700)
}

func LoadSession(dir, ticketID string) (string, bool) {
	data, err := os.ReadFile(sessionPath(dir, ticketID))
	if err != nil {
		return "", false
	}
	id, transcript, found := strings.Cut(string(data), "\n")
	if !found || !sessionUUID.MatchString(id) {
		return "", false
	}
	_, err = os.Stat(transcript)
	return id, err == nil
}

func sessionPath(dir, ticketID string) string { return filepath.Join(dir, ticketID+".codex-session") }

var sessionUUID = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
