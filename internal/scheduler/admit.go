package scheduler

import (
	"context"
	"fmt"
	"sort"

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
		ran, err := s.launch(ctx, p)
		if err != nil {
			return launched, err
		}
		if ran {
			launched = append(launched, p)
		}
	}
	return launched, nil
}

func (s *Scheduler) reserve(ctx context.Context) ([]task.Ticket, error) {
	var out []task.Ticket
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
		in, err := s.quotaIn(tx)
		if err != nil {
			return err
		}
		for _, t := range queued {
			note := func(reason string) error {
				if t.Reason == reason {
					return nil
				}
				return tx.SetReason(t.ID, reason)
			}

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
				if err := note(wait); err != nil {
					return err
				}
				continue
			}
			if blk := leaseConflict(t, held); blk != "" {
				if err := note("write scope overlaps " + blk); err != nil {
					return err
				}
				continue
			}
			in.Role, in.Scores, in.Provider, in.Live, in.Launchable = t.Brief.Role, t.Brief.Scores, t.Brief.Provider, live, s.Launchable
			ex, err := s.Rules.Route(in)
			if err != nil {
				if err := note(err.Error()); err != nil {
					return err
				}
				continue
			}
			if ex.Chosen == "" {
				if err := note(skipSummary(ex)); err != nil {
					return err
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
		if task.Overlaps(realScope(t.Brief), realScope(h.Brief)) {
			if h.Brief.Name == "" {
				return h.ID
			}
			return h.ID + " (" + h.Brief.Name + ")"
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
