package usage

import (
	"bufio"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/types"
)

func Collect(home string, cfg config.UsageConfig, now time.Time) []types.UsageReading {
	if !cfg.Enabled || home == "" {
		return nil
	}
	if now.IsZero() {
		now = time.Now()
	}
	cutoff := now.Add(-24 * time.Hour)
	var out []types.UsageReading
	claudeTok, claudeFound := collectClaude(filepath.Join(home, ".claude", "projects"), cutoff)
	out = append(out, toReading("claude", "local transcripts", claudeTok, claudeFound, cfg.Providers["claude"].WindowTokens))
	geminiTok, geminiFound := collectGemini(filepath.Join(home, ".gemini", "tmp"), cutoff)
	out = append(out, toReading("gemini", "local chats", geminiTok, geminiFound, cfg.Providers["gemini"].WindowTokens))
	return out
}

func toReading(prov, src string, tokens int64, found bool, window int64) types.UsageReading {
	r := types.UsageReading{Provider: prov, Source: src, Tokens: tokens}
	if !found {
		return r
	}
	if window > 0 {
		pct := int(tokens * 100 / window)
		if pct > 100 {
			pct = 100
		}
		r.Percent = pct
		r.Known = true
	}
	return r
}

func collectClaude(dir string, cutoff time.Time) (int64, bool) {
	var total int64
	found := false
	seen := map[string]bool{}
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(p) != ".jsonl" {
			return nil
		}
		fi, err := d.Info()
		if err != nil || fi.ModTime().Before(cutoff) {
			return nil
		}
		f, err := os.Open(p)
		if err != nil {
			return nil
		}
		defer f.Close()
		found = true
		r := bufio.NewReaderSize(f, 64*1024)
		var line []byte
		skip := false
		for {
			part, more, err := r.ReadLine()
			if err != nil {
				break
			}
			if skip || len(line)+len(part) > constants.USAGE_CLAUDE_MAX_LINE {
				skip = more
				line = line[:0]
				continue
			}
			line = append(line, part...)
			if more {
				continue
			}
			total += parseClaudeLine(line, cutoff, seen)
			line = line[:0]
		}
		return nil
	})
	return total, found
}

func parseClaudeLine(line []byte, cutoff time.Time, seen map[string]bool) int64 {
	var rec struct {
		Timestamp string                   `json:"timestamp"`
		RequestID string                   `json:"requestId"`
		Usage     *types.UsageClaudeTokens `json:"usage"`
		Message   struct {
			ID    string                   `json:"id"`
			Usage *types.UsageClaudeTokens `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &rec) != nil {
		return 0
	}
	if olderThan(rec.Timestamp, cutoff) {
		return 0
	}
	u := rec.Usage
	if rec.Message.Usage != nil {
		u = rec.Message.Usage
	}
	if u == nil {
		return 0
	}
	if rec.Message.ID != "" {
		key := rec.Message.ID + ":" + rec.RequestID
		if seen[key] {
			return 0
		}
		seen[key] = true
	}
	return claudeSum(*u)
}

func olderThan(stamp string, cutoff time.Time) bool {
	ts, err := time.Parse(time.RFC3339, stamp)
	return err == nil && ts.Before(cutoff)
}

func claudeSum(c types.UsageClaudeTokens) int64 {
	return c.Input + c.Output + c.CacheCreation + c.CacheRead
}

func collectGemini(dir string, cutoff time.Time) (int64, bool) {
	var total int64
	found := false
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		ext := filepath.Ext(p)
		if ext != ".json" && ext != ".jsonl" {
			return nil
		}
		fi, err := d.Info()
		if err != nil || fi.ModTime().Before(cutoff) {
			return nil
		}
		if fi.Size() > constants.USAGE_GEMINI_MAX_FILE {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		found = true
		if ext == ".jsonl" {
			for _, l := range strings.Split(string(b), "\n") {
				total += parseGeminiBlob([]byte(l), cutoff)
			}
			return nil
		}
		total += parseGeminiBlob(b, cutoff)
		return nil
	})
	return total, found
}

func parseGeminiBlob(b []byte, cutoff time.Time) int64 {
	var doc struct {
		Timestamp     string                 `json:"timestamp"`
		UsageMetadata *types.UsageGeminiMeta `json:"usageMetadata"`
		Messages      []struct {
			UsageMetadata *types.UsageGeminiMeta `json:"usageMetadata"`
			Tokens        int64                  `json:"tokens"`
			Timestamp     string                 `json:"timestamp"`
		} `json:"messages"`
	}
	if json.Unmarshal(b, &doc) != nil || olderThan(doc.Timestamp, cutoff) {
		return 0
	}
	var sum int64
	if doc.UsageMetadata != nil {
		sum += geminiSum(*doc.UsageMetadata)
	}
	for _, m := range doc.Messages {
		if olderThan(m.Timestamp, cutoff) {
			continue
		}
		if m.UsageMetadata != nil {
			sum += geminiSum(*m.UsageMetadata)
		} else {
			sum += m.Tokens
		}
	}
	return sum
}

func geminiSum(g types.UsageGeminiMeta) int64 {
	if g.Total > 0 {
		return g.Total
	}
	return g.Prompt + g.Candidates
}
