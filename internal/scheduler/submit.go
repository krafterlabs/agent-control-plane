package scheduler

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"acp/internal/config"
	"acp/internal/store"
	"acp/internal/task"
)

func (s *Scheduler) Preview(ctx context.Context, b task.Brief, optedIn map[string]bool) (config.Explanation, error) {
	if err := b.Validate(); err != nil {
		return config.Explanation{}, err
	}
	live := map[string]int{}
	var quota, weekly map[string]int
	if s.Store != nil {
		err := s.Store.View(ctx, func(tx *store.Tx) error {
			held, err := tx.List(holding...)
			live = countByProvider(held)
			if err != nil {
				return err
			}
			quota, weekly, err = s.quotaIn(tx)
			return err
		})
		if err != nil {
			return config.Explanation{}, err
		}
	}
	return s.Rules.Route(config.RouteInput{Role: b.Role, Scores: b.Scores, Quota: quota, Weekly: weekly, Live: live, OptedIn: optedIn, Launchable: s.Launchable})
}

func (s *Scheduler) Submit(ctx context.Context, r SubmitRequest) (task.Ticket, bool, error) {
	if err := r.Brief.Validate(); err != nil {
		return task.Ticket{}, false, err
	}
	if _, ok := s.Rules.Routes[r.Brief.Role]; !ok {
		return task.Ticket{}, false, fmt.Errorf("no route configured for role %q", r.Brief.Role)
	}
	if r.Receipt == "" {
		r.Receipt = s.id("rcpt-")
	}
	var out task.Ticket
	var created bool
	err := s.Store.Tx(ctx, func(tx *store.Tx) error {
		if ex, err := tx.ByReceipt(r.Receipt); err == nil {
			out = ex
			return nil
		}
		all, err := tx.List()
		if err != nil {
			return err
		}
		g := task.Graph{}
		byID := map[string]task.Ticket{}
		for _, t := range all {
			byID[t.ID] = t
			for _, d := range t.Deps {
				g[t.ID] = append(g[t.ID], d.On)
			}
		}
		tk := task.Ticket{ID: s.ticketID(), Brief: r.Brief, Owner: r.Owner, Receipt: r.Receipt}
		tk.Brief.Name = uniqueName(r.Brief.Name, r.Brief.Role, all)
		for _, a := range r.Brief.After {
			p, ok := byID[a]
			if !ok {
				return fmt.Errorf("unknown prerequisite %q", a)
			}
			tk.Deps = append(tk.Deps, task.Dep{On: a, Generation: p.Generation})
		}
		if err := g.WouldCycle(tk.ID, r.Brief.After); err != nil {
			return err
		}
		out, created, err = tx.Submit(tk)
		return err
	})
	return out, created, err
}

func skipSummary(e config.Explanation) string {
	if len(e.Candidates) > 0 && !slices.ContainsFunc(e.Candidates, func(c config.Candidate) bool { return c.Skip != e.Candidates[0].Skip }) {
		return e.Candidates[0].Skip
	}
	var parts []string
	for _, c := range e.Candidates {
		parts = append(parts, c.Profile+": "+c.Skip)
	}
	return "no eligible candidate (" + strings.Join(parts, "; ") + ")"
}

func uniqueName(name, role string, all []task.Ticket) string {
	base := slug(name)
	if base == "" {
		base = slug(role)
	}
	if base == "" {
		base = "ticket"
	}
	taken := map[string]bool{}
	for _, t := range all {
		taken[t.Brief.Name] = true
	}
	out := base
	for n := 2; taken[out]; n++ {
		out = fmt.Sprintf("%s-%d", base, n)
	}
	return out
}

func slug(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9', r == '.', r == '_':
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteRune(r)
		default:
			dash = true
		}
	}
	return b.String()
}
