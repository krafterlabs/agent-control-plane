package usage

import (
	"bufio"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
)

func ClaudeQuota(file []byte) []types.UsageQuota {
	type window struct {
		Used   *float64  `json:"utilization"`
		Resets time.Time `json:"resets_at"`
	}
	var doc struct {
		Cache struct {
			FetchedMs   int64 `json:"fetchedAtMs"`
			Utilization struct {
				FiveHour *window `json:"five_hour"`
				SevenDay *window `json:"seven_day"`
				Sonnet   *window `json:"seven_day_sonnet"`
			} `json:"utilization"`
		} `json:"cachedUsageUtilization"`
	}
	if json.Unmarshal(file, &doc) != nil || doc.Cache.FetchedMs <= 0 {
		return nil
	}
	at := time.UnixMilli(doc.Cache.FetchedMs).UTC()
	var out []types.UsageQuota
	add := func(pool string, w *window) {
		if w != nil && w.Used != nil && !w.Resets.IsZero() {
			out = append(out, types.UsageQuota{Pool: pool, Percent: usedPercent(*w.Used), At: at, Resets: w.Resets.UTC().Truncate(time.Second)})
		}
	}
	add(constants.QUOTA_POOL_FIVE_HOUR, doc.Cache.Utilization.FiveHour)
	add(constants.QUOTA_POOL_SEVEN_DAY, doc.Cache.Utilization.SevenDay)
	add(constants.QUOTA_POOL_SEVEN_DAY_SONNET, doc.Cache.Utilization.Sonnet)
	return out
}

func ClaudeStatusLineQuota(file []byte, at time.Time) []types.UsageQuota {
	type window struct {
		Used   *float64 `json:"used_percentage"`
		Resets int64    `json:"resets_at"`
	}
	var doc struct {
		FiveHour *window `json:"five_hour"`
		SevenDay *window `json:"seven_day"`
		Sonnet   *window `json:"seven_day_sonnet"`
	}
	if json.Unmarshal(file, &doc) != nil {
		return nil
	}
	var out []types.UsageQuota
	add := func(pool string, w *window) {
		if w != nil && w.Used != nil && w.Resets > 0 {
			out = append(out, types.UsageQuota{Pool: pool, Percent: usedPercent(*w.Used), At: at.UTC(), Resets: time.Unix(w.Resets, 0).UTC()})
		}
	}
	add(constants.QUOTA_POOL_FIVE_HOUR, doc.FiveHour)
	add(constants.QUOTA_POOL_SEVEN_DAY, doc.SevenDay)
	add(constants.QUOTA_POOL_SEVEN_DAY_SONNET, doc.Sonnet)
	return out
}

func NewestQuota(other, live []types.UsageQuota) []types.UsageQuota {
	out := slices.Clone(other)
	for _, l := range live {
		i := slices.IndexFunc(out, func(q types.UsageQuota) bool { return q.Pool == l.Pool })
		switch {
		case i < 0:
			out = append(out, l)
		case l.At.After(out[i].At):
			out[i] = l
		}
	}
	return out
}

func AgyQuota(output []byte, now time.Time) []types.UsageQuota {
	var doc struct {
		Status  string `json:"status"`
		Command struct {
			Data struct {
				Groups []struct {
					Name    string `json:"name"`
					Buckets []struct {
						Window    string    `json:"window"`
						Remaining *float64  `json:"remaining_fraction"`
						Reset     time.Time `json:"reset_time"`
					} `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if json.Unmarshal(output, &doc) != nil || doc.Status != "SUCCESS" {
		return nil
	}
	pools := map[string]string{"5h": constants.QUOTA_POOL_FIVE_HOUR, "weekly": constants.QUOTA_POOL_SEVEN_DAY}
	var out []types.UsageQuota
	for _, g := range doc.Command.Data.Groups {
		if !strings.Contains(strings.ToLower(g.Name), constants.QUOTA_ADAPTER_GEMINI) {
			continue
		}
		for _, b := range g.Buckets {
			if pool := pools[b.Window]; pool != "" && b.Remaining != nil && !b.Reset.IsZero() {
				out = append(out, types.UsageQuota{Pool: pool, Percent: usedPercent((1 - *b.Remaining) * 100), At: now.UTC(), Resets: b.Reset.UTC()})
			}
		}
	}
	return out
}

func CodexQuota(codexHome string) []types.UsageQuota {
	pending := []string{filepath.Join(codexHome, "sessions")}
	var files []types.UsageRollout
	folders := 0
	for len(pending) > 0 {
		dir := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		subdirs, found := readRolloutDir(dir)
		pending = append(pending, subdirs...)
		if len(found) > 0 {
			files = append(files, found...)
			folders++
		}
		if folders < constants.QUOTA_CODEX_DAYS && len(pending) > 0 {
			continue
		}
		if got := newestRolloutQuota(files); got != nil {
			return got
		}
		files, folders = nil, 0
	}
	return nil
}

func GrokQuota(output []byte, now time.Time) []types.UsageQuota {
	var doc struct {
		Status         string   `json:"status"`
		Period         string   `json:"period"`
		UsedPercent    *float64 `json:"usedPercent"`
		ResetsAt       string   `json:"resetsAt"`
		PartialFailure any      `json:"partialFailure"`
	}
	if json.Unmarshal(output, &doc) != nil || doc.Status != "ok" || doc.Period != "weekly" || doc.UsedPercent == nil || doc.PartialFailure != nil {
		return nil
	}
	resets, err := time.Parse(time.RFC3339, doc.ResetsAt)
	if err != nil {
		return nil
	}
	return []types.UsageQuota{{Pool: constants.QUOTA_POOL_SEVEN_DAY, Percent: usedPercent(*doc.UsedPercent), At: now.UTC(), Resets: resets.UTC()}}
}

func ClaudeUsageQuota(output []byte, now time.Time) []types.UsageQuota {
	var doc struct {
		IsError bool   `json:"is_error"`
		Result  string `json:"result"`
	}
	if json.Unmarshal(output, &doc) != nil || doc.IsError {
		return nil
	}
	line := regexp.MustCompile(constants.QUOTA_CLAUDE_USAGE_LINE)
	var got []types.UsageQuota
	for _, text := range strings.Split(doc.Result, "\n") {
		m := line.FindStringSubmatch(strings.TrimSpace(text))
		if m == nil {
			continue
		}
		pct, _ := strconv.Atoi(m[2])
		got = append(got, types.UsageQuota{Pool: constants.QUOTA_CLAUDE_USAGE_POOLS[m[1]], Percent: usedPercent(float64(pct)), At: now.UTC(), Resets: claudeResetTime(m[3], m[4], now)})
	}
	return got
}

func usedPercent(v float64) int {
	return int(math.Ceil(min(max(v, 0), 100) - 1e-9))
}

func readRolloutDir(dir string) (subdirs []string, files []types.UsageRollout) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil
	}
	for _, e := range entries {
		p := filepath.Join(dir, e.Name())
		if e.IsDir() {
			subdirs = append(subdirs, p)
			continue
		}
		if !strings.HasPrefix(e.Name(), "rollout-") || filepath.Ext(p) != ".jsonl" {
			continue
		}
		if fi, err := e.Info(); err == nil {
			files = append(files, types.UsageRollout{Path: p, Mod: fi.ModTime()})
		}
	}
	return subdirs, files
}

func newestRolloutQuota(files []types.UsageRollout) []types.UsageQuota {
	sort.Slice(files, func(i, j int) bool { return files[i].Mod.After(files[j].Mod) })
	for _, f := range files[:min(len(files), constants.QUOTA_CODEX_FILES)] {
		if got := codexFileQuota(f.Path); got != nil {
			return got
		}
	}
	return nil
}

func codexFileQuota(path string) []types.UsageQuota {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var last []types.UsageQuota
	var line []byte
	oversized := false
	r := bufio.NewReader(f)
	for {
		chunk, err := r.ReadSlice('\n')
		if !oversized {
			line = append(line, chunk...)
			oversized = len(line) > constants.USAGE_CLAUDE_MAX_LINE
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if !oversized {
			if got := codexLineQuota(line); got != nil {
				last = got
			}
		}
		if err != nil {
			return last
		}
		line, oversized = line[:0], false
	}
}

func codexLineQuota(line []byte) []types.UsageQuota {
	type window struct {
		Used     *float64 `json:"used_percent"`
		Minutes  int      `json:"window_minutes"`
		ResetsAt int64    `json:"resets_at"`
		ResetsIn int64    `json:"resets_in_seconds"`
	}
	var ev struct {
		At      time.Time `json:"timestamp"`
		Payload struct {
			Type   string `json:"type"`
			Limits struct {
				Primary   *window `json:"primary"`
				Secondary *window `json:"secondary"`
			} `json:"rate_limits"`
		} `json:"payload"`
	}
	if json.Unmarshal(line, &ev) != nil || ev.Payload.Type != "token_count" || ev.At.IsZero() {
		return nil
	}
	pools := map[int]string{300: constants.QUOTA_POOL_FIVE_HOUR, 10080: constants.QUOTA_POOL_SEVEN_DAY}
	var out []types.UsageQuota
	for _, w := range []*window{ev.Payload.Limits.Primary, ev.Payload.Limits.Secondary} {
		if w == nil || w.Used == nil || pools[w.Minutes] == "" {
			continue
		}
		var resets time.Time
		switch {
		case w.ResetsAt > 0:
			resets = time.Unix(w.ResetsAt, 0)
		case w.ResetsIn > 0:
			resets = ev.At.Add(time.Duration(w.ResetsIn) * time.Second)
		default:
			continue
		}
		out = append(out, types.UsageQuota{Pool: pools[w.Minutes], Percent: usedPercent(*w.Used), At: ev.At.UTC(), Resets: resets.UTC()})
	}
	return out
}

func claudeResetTime(when, zone string, now time.Time) time.Time {
	loc, err := time.LoadLocation(zone)
	if when == "" || err != nil {
		return time.Time{}
	}
	local := now.In(loc)
	for _, layout := range constants.QUOTA_CLAUDE_RESET_DATED {
		if t, err := time.ParseInLocation(layout, when, loc); err == nil {
			at := time.Date(local.Year(), t.Month(), t.Day(), t.Hour(), t.Minute(), 0, 0, loc)
			if at.Before(now.Add(-24 * time.Hour)) {
				at = at.AddDate(1, 0, 0)
			}
			return at.UTC()
		}
	}
	for _, layout := range constants.QUOTA_CLAUDE_RESET_TIME {
		if t, err := time.ParseInLocation(layout, when, loc); err == nil {
			at := time.Date(local.Year(), local.Month(), local.Day(), t.Hour(), t.Minute(), 0, 0, loc)
			if !at.After(now) {
				at = at.AddDate(0, 0, 1)
			}
			return at.UTC()
		}
	}
	return time.Time{}
}
