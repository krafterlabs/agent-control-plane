package scheduler

import (
	"acp/internal/constants"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"acp/internal/config"
	"acp/internal/store"
	"acp/internal/task"
)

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

func (s *Scheduler) ticketID() string {
	if s.NewID != nil {
		return "T" + s.NewID()
	}
	var b [16]byte
	rand.Read(b[:])
	ms := uint64(s.now().UnixMilli())
	for i := 0; i < 6; i++ {
		b[i] = byte(ms >> (8 * (5 - i)))
	}
	b[6] = b[6]&0x0f | 0x70
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

func (s *Scheduler) grace() time.Duration {
	if s.Grace > 0 {
		return s.Grace
	}
	return 30 * time.Second
}

func (s *Scheduler) quotaIn(tx *store.Tx) (config.RouteInput, error) {
	rows, err := tx.Quotas(s.now())
	return config.RouteInput{
		Quota:  store.MaxQuota(rows),
		Weekly: store.PoolQuota(rows, constants.QUOTA_POOL_SEVEN_DAY),
		Sonnet: store.PoolQuota(rows, constants.QUOTA_POOL_SEVEN_DAY_SONNET),
	}, err
}

var holding = []task.State{task.Reserved, task.Running, task.Reported, task.Uncertain, task.Blocked}

func countByProvider(ts []task.Ticket) map[string]int {
	m := map[string]int{}
	for _, t := range ts {
		m[t.Provider]++
	}
	return m
}
