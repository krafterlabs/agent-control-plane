package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"acp/internal/constants"
)

func agentRows(snap Snapshot, query string, g glyphs, bucket string) []row {
	f := newForest(snap.Tickets, snap.Sessions)
	f.bucket, f.now = bucket, snap.At
	if query != "" {
		f.bucket = BUCKET_ALL
	}
	f.subs = subsByParent(snap.Native)
	var roots []branch
	for _, s := range snap.Sessions {
		if _, merged := f.merged[s.ID]; !merged {
			if b, ok := f.grow(sessionKey(s.ID), sessionRow(s), query); ok {
				roots = append(roots, b)
			}
		}
	}
	for _, t := range snap.Tickets {
		if f.parent[t.ID] == "" {
			if b, ok := f.grow(ticketKey(t.ID), ticketRow(t), query); ok {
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

func sessionRow(s Session) row {
	return row{Ticket: Ticket{ID: s.ID, Role: s.Role, State: s.State, Provider: s.App}, sess: s, key: sessionKey(s.ID), session: true}
}

func ticketRow(t Ticket) row { return row{Ticket: t, key: ticketKey(t.ID)} }

func subsByParent(native []SubSummary) map[string]SubSummary {
	out := map[string]SubSummary{}
	for _, n := range native {
		s := out[n.Parent]
		s.Done += n.Done
		s.Stale += n.Stale
		s.Subs = append(s.Subs, n.Subs...)
		out[n.Parent] = s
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
		if k, ok := f.grow(ticketKey(t.ID), ticketRow(t), query); ok {
			b.kids = append(b.kids, k)
		}
	}
	liveFirst(b.kids)
	b.row.match = matches(r, query)
	shown := b.row.match && f.visible(r)
	b.live = r.session && r.State != "ended" || !r.session && !terminalState(r.State)
	for _, k := range b.kids {
		b.live = b.live || k.live
	}
	if shown && query == "" {
		b.kids = append(f.subRows(r), b.kids...)
	}
	return b, shown || len(b.kids) > 0
}

func (f forest) subRows(r row) []branch {
	parent := r.ID
	if !r.session {
		parent = constants.SESSION_RUN_PREFIX + r.ID
	}
	s := f.subs[parent]
	var out []branch
	for _, sub := range s.Subs {
		if sub.State != "running" {
			continue
		}
		id := sub.ID
		if len(id) > SUB_ID_WIDTH {
			id = id[:SUB_ID_WIDTH]
		}
		note := "sub-agent " + id + "  running"
		if !sub.Since.IsZero() && !f.now.IsZero() {
			note += " " + shortDur(max(f.now.Sub(sub.Since), time.Duration(0)))
		}
		out = append(out, branch{row: row{note: note}})
	}
	var parts []string
	if s.Done > 0 {
		parts = append(parts, plural(s.Done, "sub-agent")+" finished")
	}
	if s.Stale > 0 {
		parts = append(parts, plural(s.Stale, "sub-agent")+" silent")
	}
	if len(parts) > 0 {
		out = append(out, branch{row: row{note: strings.Join(parts, ", ")}})
	}
	return out
}

func (f forest) visible(r row) bool {
	if f.bucket == BUCKET_ALL {
		return true
	}
	if r.session {
		return f.bucket == BUCKET_ACTIVE && r.State != "ended"
	}
	return inBucket(r.State, f.bucket)
}

func inBucket(state, bucket string) bool {
	switch bucket {
	case BUCKET_ALL:
		return true
	case BUCKET_ACTIVE:
		return !terminalState(state)
	}
	for _, b := range BUCKETS {
		if b.key == bucket {
			return b.state == state
		}
	}
	return false
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

func appendKids(out []row, kids []branch, rails []string, g glyphs) []row {
	for i, k := range kids {
		joint, rail := g.tee, g.v+"  "
		if i == len(kids)-1 {
			joint, rail = g.elbow, "   "
		}
		r := k.row
		r.prefix = strings.Join(rails[max(len(rails)-TREE_MAX_RAILS, 0):], "") + joint + " "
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

func matches(r row, query string) bool {
	if query == "" {
		return true
	}
	t := r.Ticket
	hay := strings.Join([]string{t.ID, t.Name, t.Role, t.Provider, appName(t.Provider), t.Model, t.Reason, t.Scope, r.sess.Dir, t.State, stateLabels[t.State].word}, " ")
	return strings.Contains(strings.ToLower(hay), query)
}

func terminalState(state string) bool {
	return state == "closed" || state == "failed" || state == "dropped"
}

func appName(provider string) string {
	if n, ok := APP_NAMES[provider]; ok {
		return n
	}
	return provider
}

func sessionKey(id string) string { return "s:" + id }

func ticketKey(id string) string { return "t:" + id }
