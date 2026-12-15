package scheduler

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"time"

	"acp/internal/store"
	"acp/internal/task"
)

func SessionID(ticket string) string { return "run-" + ticket }

func (s *Scheduler) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Scheduler) id(prefix string) string {
	if s.NewID != nil {
		return prefix + s.NewID()
	}
	b := make([]byte, 5)
	rand.Read(b)
	return prefix + hex.EncodeToString(b)
}

func (s *Scheduler) grace() time.Duration {
	if s.Grace > 0 {
		return s.Grace
	}
	return 30 * time.Second
}

func (s *Scheduler) quotaIn(tx *store.Tx) (map[string]int, error) {
	rows, err := tx.Quotas(s.now())
	return store.MaxQuota(rows), err
}

var holding = []task.State{task.Reserved, task.Running, task.Reported, task.Uncertain, task.Blocked}

func countByProvider(ts []task.Ticket) map[string]int {
	m := map[string]int{}
	for _, t := range ts {
		m[t.Provider]++
	}
	return m
}

func (s *Scheduler) foreign(ctx context.Context) map[string]int {
	if s.Foreign == nil {
		return nil
	}
	return s.Foreign(ctx)
}

func addCounts(dst, src map[string]int) {
	for k, v := range src {
		dst[k] += v
	}
}
