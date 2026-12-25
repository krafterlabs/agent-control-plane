package usage

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"acp/internal/constants"
	"acp/internal/types"
	"acp/internal/utils"
)

func TicketModels(claudeDir, cachePath string, ids []string) map[string]map[string]types.UsageSplit {
	cache := map[string]types.UsageCacheEntry{}
	if data, err := os.ReadFile(cachePath); err == nil && json.Unmarshal(data, &cache) != nil {
		cache = map[string]types.UsageCacheEntry{}
	}
	out, changed := map[string]map[string]types.UsageSplit{}, false
	for _, id := range ids {
		files := sessionFiles(claudeDir, id)
		if len(files) == 0 {
			continue
		}
		stamp := stampFiles(files)
		entry, known := cache[id]
		if !known || entry.Stamp != stamp {
			entry = types.UsageCacheEntry{Stamp: stamp, Models: readSession(files, id)}
			cache[id], changed = entry, true
		}
		out[id] = entry.Models
	}
	if changed {
		if data, err := json.Marshal(cache); err == nil {
			_ = utils.WriteFileAtomic(cachePath, data, 0o600, 0o700)
		}
	}
	return out
}

func ClaudeSession(claudeDir, sessionID string) (map[string]types.UsageSplit, bool) {
	files := sessionFiles(claudeDir, sessionID)
	if len(files) == 0 {
		return nil, false
	}
	return readSession(files, sessionID), true
}

func sessionFiles(claudeDir, sessionID string) []string {
	if sessionID == "" || strings.ContainsAny(sessionID, `/\*?[`) || strings.Contains(sessionID, "..") {
		return nil
	}
	root := filepath.Join(claudeDir, "projects", "*")
	files, _ := filepath.Glob(filepath.Join(root, sessionID+".jsonl"))
	subagents, _ := filepath.Glob(filepath.Join(root, sessionID, "subagents", "*.jsonl"))
	return append(files, subagents...)
}

func stampFiles(files []string) string {
	var b strings.Builder
	for _, p := range files {
		if info, err := os.Stat(p); err == nil {
			fmt.Fprintf(&b, "%s:%d:%d;", p, info.Size(), info.ModTime().UnixNano())
		}
	}
	return b.String()
}

func readSession(files []string, sessionID string) map[string]types.UsageSplit {
	sums, seen := map[string]types.UsageSplit{}, map[string]bool{}
	for _, p := range files {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		r := bufio.NewReaderSize(f, 64*1024)
		for {
			line, err := r.ReadBytes('\n')
			if len(line) > 0 && len(line) <= constants.USAGE_CLAUDE_MAX_LINE {
				addClaudeLine(line, sessionID, seen, sums)
			}
			if err != nil {
				break
			}
		}
		f.Close()
	}
	return sums
}

func addClaudeLine(line []byte, sessionID string, seen map[string]bool, sums map[string]types.UsageSplit) {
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
	sum := sums[rec.Message.Model]
	sum.Input += u.Input
	sum.Output += u.Output
	sum.CacheWrite += u.CacheCreation
	sum.CacheRead += u.CacheRead
	sums[rec.Message.Model] = sum
}
