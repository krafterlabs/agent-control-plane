package scheduler

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
)

func (s *Scheduler) Preview(ctx context.Context, b task.Brief) (config.Explanation, error) {
	if err := b.Validate(); err != nil {
		return config.Explanation{}, err
	}
	in, err := s.routeInput(ctx)
	if err != nil {
		return config.Explanation{}, err
	}
	in.Role, in.Scores, in.Provider, in.OptedIn = b.Role, b.Scores, b.Provider, optedIn(b.Allow)
	return s.Rules.Route(in)
}

func (s *Scheduler) Picks(ctx context.Context, role string) (map[string]config.Explanation, error) {
	in, err := s.routeInput(ctx)
	if err != nil {
		return nil, err
	}
	in.Role = role
	out := map[string]config.Explanation{}
	for band := range s.Rules.Scoring.Bands {
		in.Band = band
		if out[band], err = s.Rules.Route(in); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func (s *Scheduler) Submit(ctx context.Context, r SubmitRequest) (task.Ticket, bool, error) {
	if err := r.Brief.Validate(); err != nil {
		return task.Ticket{}, false, err
	}
	if err := s.Rules.Removed(r.Brief.Role); err != nil {
		return task.Ticket{}, false, err
	}
	if _, ok := s.Rules.RouteFor(r.Brief.Role); !ok {
		return task.Ticket{}, false, fmt.Errorf("no route configured for role %q", r.Brief.Role)
	}
	if r.Brief.Provider != "" {
		if _, err := s.Rules.Route(config.RouteInput{Role: r.Brief.Role, Scores: r.Brief.Scores, Provider: r.Brief.Provider}); err != nil {
			return task.Ticket{}, false, err
		}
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
		if r.Reviews != "" {
			if byID[r.Reviews].State != task.Reported {
				return fmt.Errorf("only reported work can be reviewed: %s is %s", r.Reviews, byID[r.Reviews].State)
			}
		}
		out, created, err = tx.Submit(tk)
		if err != nil || !created || r.Reviews == "" {
			return err
		}
		return tx.Event(out.ID, constants.EVENT_REVIEW_OF, r.Reviews+" "+byID[r.Reviews].Attempt)
	})
	return out, created, err
}

func skipSummary(e config.Explanation) string {
	installed := slices.DeleteFunc(slices.Clone(e.Candidates), func(c config.Candidate) bool {
		return strings.HasSuffix(c.Skip, constants.SKIP_NOT_INSTALLED_SUFFIX)
	})
	if len(installed) > 0 {
		e.Candidates = installed
	}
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

func optedIn(allow []string) map[string]bool {
	out := map[string]bool{}
	for _, p := range allow {
		out[p] = true
	}
	return out
}

func (s *Scheduler) routeInput(ctx context.Context) (config.RouteInput, error) {
	live := map[string]int{}
	var in config.RouteInput
	if s.Store != nil {
		err := s.Store.View(ctx, func(tx *store.Tx) error {
			held, err := tx.List(task.HOLDING_STATES...)
			live = countByProvider(held)
			if err != nil {
				return err
			}
			in, err = s.quotaIn(tx)
			return err
		})
		if err != nil {
			return in, err
		}
	}
	in.Live, in.Launchable = live, s.Launchable
	return in, nil
}
