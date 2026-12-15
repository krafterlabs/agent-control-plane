package scheduler

import (
	"context"
	"fmt"
	"sort"

	"acp/internal/config"
	"acp/internal/store"
	"acp/internal/task"
)

func (s *Scheduler) Tick(ctx context.Context) ([]task.Ticket, error) {
	s.sweepBriefs(ctx)
	s.pruneEnded(ctx)
	reserved, err := s.reserve(ctx)
	if err != nil {
		return nil, err
	}
	var launched []task.Ticket
	for _, p := range reserved {
		if err := s.launch(ctx, p); err != nil {
			return launched, err
		}
		launched = append(launched, p)
	}
	return launched, nil
}

func (s *Scheduler) reserve(ctx context.Context) ([]task.Ticket, error) {
	var out []task.Ticket
	foreign := s.foreign(ctx)
	err := s.Store.Tx(ctx, func(tx *store.Tx) error {
		out = nil
		all, err := tx.List()
		if err != nil {
			return err
		}
		byID := map[string]task.Ticket{}
		var queued, held []task.Ticket
		for _, t := range all {
			byID[t.ID] = t
			switch {
			case t.State == task.Queued:
				queued = append(queued, t)
			case t.State.HoldsCapacity():
				held = append(held, t)
			}
		}
		eff := effectivePriority(all, queued)
		sort.SliceStable(queued, func(i, j int) bool {
			a, b := queued[i], queued[j]
			if eff[a.ID] != eff[b.ID] {
				return eff[a.ID] > eff[b.ID]
			}
			if a.Arrival != b.Arrival {
				return a.Arrival < b.Arrival
			}
			return a.ID < b.ID
		})
		live := countByProvider(held)
		addCounts(live, foreign)
		quota, err := s.quotaIn(tx)
		if err != nil {
			return err
		}
		for _, t := range queued {

			wait, broken := "", ""
			for _, d := range t.Deps {
				switch task.CheckDep(d, byID[d.On]) {
				case task.DepBroken:
					broken = fmt.Sprintf("prerequisite %s is %s or changed", d.On, byID[d.On].State)
				case task.DepPending:
					if wait == "" {
						wait = "waiting for " + d.On
					}
				}
			}
			if broken != "" {
				if err := tx.Move(t.ID, task.Queued, task.Stale, broken); err != nil {
					return err
				}
				continue
			}
			if wait != "" {
				if t.Reason != wait {
					tx.SetReason(t.ID, wait)
				}
				continue
			}
			if blk := leaseConflict(t, held); blk != "" {
				if reason := "write scope overlaps " + blk; t.Reason != reason {
					tx.SetReason(t.ID, reason)
				}
				continue
			}
			ex, err := s.Rules.Route(config.RouteInput{Role: t.Brief.Role, Scores: t.Brief.Scores, Quota: quota, Live: live, Launchable: s.Launchable})
			if err != nil {
				if t.Reason != err.Error() {
					tx.SetReason(t.ID, err.Error())
				}
				continue
			}
			if ex.Chosen == "" {
				if reason := skipSummary(ex); t.Reason != reason {
					tx.SetReason(t.ID, reason)
				}
				continue
			}
			prov := s.Rules.Profiles[ex.Chosen].Provider
			attempt := s.id("att-")
			if err := tx.Reserve(t.ID, attempt, prov, ex.Chosen, s.now()); err != nil {
				return err
			}
			t.State, t.Attempt, t.Provider, t.Profile = task.Reserved, attempt, prov, ex.Chosen
			held = append(held, t)
			live[prov]++
			out = append(out, t)
		}
		return nil
	})
	return out, err
}

func leaseConflict(t task.Ticket, held []task.Ticket) string {
	for _, h := range held {
		if task.Overlaps(t.Brief.Scope, h.Brief.Scope) {
			return h.ID
		}
	}
	return ""
}

func effectivePriority(all, queued []task.Ticket) map[string]task.Priority {
	g := task.Graph{}
	pri := map[string]task.Priority{}
	for _, t := range all {
		pri[t.ID] = t.Brief.Priority
		for _, d := range t.Deps {
			g[t.ID] = append(g[t.ID], d.On)
		}
	}
	state := map[string]task.State{}
	for _, t := range all {
		state[t.ID] = t.State
	}
	eff := map[string]task.Priority{}
	for _, t := range queued {
		e := t.Brief.Priority
		for _, d := range g.Dependents(t.ID) {
			if state[d] == task.Queued && pri[d] > e {
				e = pri[d]
			}
		}
		eff[t.ID] = e
	}
	return eff
}
