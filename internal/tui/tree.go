package tui

import (
	"sort"
	"strings"
)

func agentRows(tickets []Ticket, sessions []Session, query string, g glyphs, all bool) []row {
	f := newForest(tickets, sessions)
	f.all = all
	var roots []branch
	for _, s := range sessions {
		if _, merged := f.merged[s.ID]; !merged {
			if b, ok := f.grow(sessionKey(s.ID), row{Ticket: Ticket{ID: s.ID, Role: s.Role, State: s.State}, session: true}, query); ok {
				roots = append(roots, b)
			}
		}
	}
	for _, t := range tickets {
		if f.parent[t.ID] == "" {
			if b, ok := f.grow(ticketKey(t.ID), row{Ticket: t}, query); ok {
				roots = append(roots, b)
			}
		}
	}
	liveFirst(roots)
	var out []row
	for _, b := range roots {
		out = append(out, b.row)
		out = appendKids(out, b.kids, nil, g)
	}
	return out
}

func newForest(tickets []Ticket, sessions []Session) forest {
	f := forest{merged: map[string]string{}, parent: map[string]string{}, kids: map[string][]Ticket{}}
	exists := map[string]bool{}
	for _, t := range tickets {
		exists[t.ID] = true
	}
	top := map[string]bool{}
	for _, s := range sessions {
		if exists[s.Ticket] {
			f.merged[s.ID] = s.Ticket
		} else {
			top[s.ID] = true
		}
	}
	owner := map[string]string{}
	for _, t := range tickets {
		if id, ok := f.merged[t.Owner]; ok {
			owner[t.ID] = id
		}
	}
	for _, t := range tickets {
		switch {
		case top[t.Owner]:
			f.parent[t.ID] = sessionKey(t.Owner)
		case owner[t.ID] != "" && !inCycle(t.ID, owner):
			f.parent[t.ID] = ticketKey(owner[t.ID])
		}
		if p := f.parent[t.ID]; p != "" {
			f.kids[p] = append(f.kids[p], t)
		}
	}
	return f
}

func (f forest) grow(key string, r row, query string) (branch, bool) {
	b := branch{row: r}
	for _, t := range f.kids[key] {
		if k, ok := f.grow(ticketKey(t.ID), row{Ticket: t}, query); ok {
			b.kids = append(b.kids, k)
		}
	}
	liveFirst(b.kids)
	b.row.match = matches(r.Ticket, query)
	shown := b.row.match && f.visible(r)
	b.live = r.session && r.State != "ended" || !r.session && !terminalState(r.State)
	for _, k := range b.kids {
		b.live = b.live || k.live
	}
	return b, shown || len(b.kids) > 0
}

func (f forest) visible(r row) bool {
	if r.session {
		return f.all || r.State != "ended"
	}
	return !queuedState(r.State) && (f.all || !terminalState(r.State))
}

func appendKids(out []row, kids []branch, rails []string, g glyphs) []row {
	for i, k := range kids {
		joint, rail := g.tee, g.v+"  "
		if i == len(kids)-1 {
			joint, rail = g.elbow, "   "
		}
		r := k.row
		r.prefix = "  " + strings.Join(rails[max(len(rails)-treeMaxRails, 0):], "") + joint + " "
		out = append(out, r)
		out = appendKids(out, k.kids, append(rails[:len(rails):len(rails)], rail), g)
	}
	return out
}

func liveFirst(bs []branch) {
	sort.SliceStable(bs, func(i, j int) bool { return bs[i].live && !bs[j].live })
}

func inCycle(id string, owner map[string]string) bool {
	seen := map[string]bool{}
	for cur := owner[id]; cur != "" && !seen[cur]; cur = owner[cur] {
		if cur == id {
			return true
		}
		seen[cur] = true
	}
	return false
}

func matches(t Ticket, query string) bool {
	return query == "" || strings.Contains(strings.ToLower(t.ID+" "+t.Name+" "+t.Role+" "+t.Provider+" "+t.State+" "+stateLabels[t.State].word), query)
}

func queuedState(state string) bool { return state == "queued" || state == "stale" }

func terminalState(state string) bool {
	return state == "closed" || state == "failed" || state == "dropped"
}

func sessionKey(id string) string { return "s:" + id }

func ticketKey(id string) string { return "t:" + id }
