package usage

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"acp/internal/constants"
	"acp/internal/types"
)

func ClaudeSession(claudeDir, sessionID string) (types.UsageSplit, string, bool) {
	var sum types.UsageSplit
	if sessionID == "" || strings.ContainsAny(sessionID, `/\`) || strings.Contains(sessionID, "..") {
		return sum, "", false
	}
	var model string
	found := false
	seen := map[string]bool{}
	_ = filepath.WalkDir(filepath.Join(claudeDir, "projects"), func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != sessionID+".jsonl" {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()
		found = true
		r := bufio.NewReaderSize(f, 64*1024)
		for {
			line, err := r.ReadBytes('\n')
			if len(line) > 0 && len(line) <= constants.USAGE_CLAUDE_MAX_LINE {
				addClaudeLine(line, sessionID, seen, &sum, &model)
			}
			if err != nil {
				break
			}
		}
		return nil
	})
	return sum, model, found
}

func addClaudeLine(line []byte, sessionID string, seen map[string]bool, sum *types.UsageSplit, model *string) {
	var rec struct {
		SessionID string `json:"sessionId"`
		RequestID string `json:"requestId"`
		Message   struct {
			ID    string                   `json:"id"`
			Model string                   `json:"model"`
			Usage *types.UsageClaudeTokens `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &rec) != nil || rec.SessionID != sessionID || rec.Message.Usage == nil {
		return
	}
	if rec.Message.ID != "" {
		key := rec.Message.ID + ":" + rec.RequestID
		if seen[key] {
			return
		}
		seen[key] = true
	}
	u := rec.Message.Usage
	sum.Input += u.Input
	sum.Output += u.Output
	sum.CacheWrite += u.CacheCreation
	sum.CacheRead += u.CacheRead
	if rec.Message.Model != "" {
		*model = rec.Message.Model
	}
}
