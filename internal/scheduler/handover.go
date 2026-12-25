package scheduler

import (
	"context"
	"fmt"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/utils"
)

func (s *Scheduler) Handover(ctx context.Context, id, to string, state func(store.Session) string) error {
	return s.Store.Tx(ctx, func(tx *store.Tx) error {
		t, err := tx.Get(id)
		if err != nil {
			return err
		}
		all, err := tx.Sessions()
		if err != nil {
			return err
		}
		known := map[string]store.Session{}
		for _, x := range all {
			known[x.ID] = x
		}
		next, found := known[to]
		if !found || utils.SessionRole(next.Role) != constants.SESSION_ROLE_ORCHESTRATOR || state(next) != "live" {
			return fmt.Errorf("%w: %q is not a live orchestrator session", ERR_HANDOVER, to)
		}
		if old, found := known[t.Owner]; !found || state(old) != "ended" {
			return fmt.Errorf("%w: the owner of %s has not ended", ERR_HANDOVER, t.Label())
		}
		if err := tx.SetOwner(id, to); err != nil {
			return err
		}
		return tx.Event(id, constants.EVENT_HANDED_OVER, t.Owner+" to "+to)
	})
}
