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
)

func Collect(home string, cfg config.UsageConfig, now time.Time) []Reading {
	if !cfg.Enabled || home == "" {
		return nil
	}
	if now.IsZero() {
		now = time.Now()
	}
	cutoff := now.Add(-24 * time.Hour)
	var out []Reading
	claudeTok, claudeFound := collectClaude(filepath.Join(home, ".claude", "projects"), cutoff)
	out = append(out, toReading("claude", "local transcripts", claudeTok, claudeFound, cfg.Providers["claude"].WindowTokens))
	geminiTok, geminiFound := collectGemini(filepath.Join(home, ".gemini", "tmp"), cutoff)
	out = append(out, toReading("gemini", "local chats", geminiTok, geminiFound, cfg.Providers["gemini"].WindowTokens))
	return out
}

func toReading(prov, src string, tokens int64, found bool, window int64) Reading {
	r := Reading{Provider: prov, Source: src, Tokens: tokens}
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
			if skip || len(line)+len(part) > claudeMaxLine {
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
		Timestamp string        `json:"timestamp"`
		RequestID string        `json:"requestId"`
		Usage     *claudeTokens `json:"usage"`
		Message   struct {
			ID    string        `json:"id"`
			Usage *claudeTokens `json:"usage"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &rec) != nil {
		return 0
	}
	if ts, err := time.Parse(time.RFC3339, rec.Timestamp); err == nil && ts.Before(cutoff) {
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
	return u.sum()
}

func (c claudeTokens) sum() int64 {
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
		if fi.Size() > geminiMaxFile {
			return nil
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		found = true
		if ext == ".jsonl" {
			for _, l := range strings.Split(string(b), "\n") {
				total += parseGeminiBlob([]byte(l))
			}
			return nil
		}
		total += parseGeminiBlob(b)
		return nil
	})
	return total, found
}

func parseGeminiBlob(b []byte) int64 {
	var doc struct {
		UsageMetadata *geminiMeta `json:"usageMetadata"`
		Messages      []struct {
			UsageMetadata *geminiMeta `json:"usageMetadata"`
			Tokens        int64       `json:"tokens"`
		} `json:"messages"`
	}
	if json.Unmarshal(b, &doc) != nil {
		return 0
	}
	var sum int64
	if doc.UsageMetadata != nil {
		sum += doc.UsageMetadata.sum()
	}
	for _, m := range doc.Messages {
		if m.UsageMetadata != nil {
			sum += m.UsageMetadata.sum()
		} else {
			sum += m.Tokens
		}
	}
	return sum
}

func (g geminiMeta) sum() int64 {
	if g.Total > 0 {
		return g.Total
	}
	return g.Prompt + g.Candidates
}
