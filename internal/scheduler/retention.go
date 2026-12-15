package scheduler

import (
	"context"

	"acp/internal/store"
)

func (s *Scheduler) pruneEnded(ctx context.Context) {
	days := s.Rules.RetentionDays
	if days <= 0 {
		return
	}
	var ids []string
	err := s.Store.Tx(ctx, func(tx *store.Tx) (e error) {
		ids, e = tx.PruneEnded(s.now().AddDate(0, 0, -days))
		return
	})
	if err != nil {
		return
	}
	for _, id := range ids {
		s.dropBrief(id)
	}
}
