package task

import (
	"fmt"
	"sort"
)

func (g Graph) WouldCycle(id string, deps []string) error {
	for _, d := range deps {
		if d == id {
			return fmt.Errorf("%w: %s depends on itself", ErrCycle, id)
		}
		if g.reaches(d, id, map[string]bool{}) {
			return fmt.Errorf("%w: %s -> %s", ErrCycle, id, d)
		}
	}
	return nil
}

func (g Graph) Dependents(id string) []string {
	rev := map[string][]string{}
	for k, ds := range g {
		for _, d := range ds {
			rev[d] = append(rev[d], k)
		}
	}
	seen := map[string]bool{}
	var walk func(string)
	walk = func(n string) {
		for _, c := range rev[n] {
			if !seen[c] {
				seen[c] = true
				walk(c)
			}
		}
	}
	walk(id)
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

func CheckDep(d Dep, parent Ticket) DepStatus {
	switch parent.State {
	case Failed, Dropped:
		return DepBroken
	case Closed:
		if parent.Generation != d.Generation {
			return DepBroken
		}
		return DepReady
	case Stale:
		return DepBroken
	}
	if parent.Generation != d.Generation && d.Generation != 0 {
		return DepBroken
	}
	return DepPending
}

func (g Graph) reaches(from, target string, seen map[string]bool) bool {
	if from == target {
		return true
	}
	if seen[from] {
		return false
	}
	seen[from] = true
	for _, n := range g[from] {
		if g.reaches(n, target, seen) {
			return true
		}
	}
	return false
}
