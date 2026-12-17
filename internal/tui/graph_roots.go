package tui

import (
	"fmt"
	"sort"
	"strings"

	"acp/internal/constants"
)

func (m *Model) graphFix() (*graphModel, int) {
	if m.gm == nil {
		m.gm = buildGraphModel(m.snap)
	}
	g := m.gm
	if len(g.roots) == 0 {
		return g, -1
	}
	for i, r := range g.roots {
		if r.find(m.gsel) != nil {
			return g, i
		}
	}
	m.gsel = g.roots[0].first()
	return g, 0
}

func (m *Model) graphRow() (row, bool) {
	if !m.have {
		return row{}, false
	}
	g, i := m.graphFix()
	if i < 0 {
		return row{}, false
	}
	if n := g.roots[i].find(m.gsel); n != nil {
		return n.row, true
	}
	return row{}, false
}

func (m *Model) graphSwitch(step int) {
	g, i := m.graphFix()
	if i < 0 {
		return
	}
	m.gsel = g.roots[(i+step+len(g.roots))%len(g.roots)].first()
	m.graphChanged()
}

func (m *Model) graphMove(step int) {
	g, i := m.graphFix()
	if i < 0 {
		return
	}
	q := m.query()
	var seq []string
	for ri, r := range g.roots {
		if q == "" && ri != i {
			continue
		}
		for _, n := range r.flat {
			if matches(n.row, q) {
				seq = append(seq, n.row.key)
			}
		}
	}
	if len(seq) == 0 {
		return
	}
	at := -1
	for j, k := range seq {
		if k == m.gsel {
			at = j
		}
	}
	switch {
	case at < 0 && step > 0:
		at = 0
	case at < 0:
		at = len(seq) - 1
	default:
		at = min(max(at+step, 0), len(seq)-1)
	}
	m.gsel, m.scroll = seq[at], 0
	m.graphChanged()
}

func (m *Model) graphSearch() {
	g, i := m.graphFix()
	q := m.query()
	if i < 0 || q == "" {
		return
	}
	if n := g.roots[i].find(m.gsel); n != nil && matches(n.row, q) {
		return
	}
	for _, r := range g.roots {
		for _, n := range r.flat {
			if matches(n.row, q) {
				m.gsel = n.row.key
				m.graphChanged()
				return
			}
		}
	}
}

func (m *Model) graphChanged() {
	m.graph, m.gfollow = nil, true
}

func (m *Model) query() string {
	return strings.ToLower(strings.TrimSpace(m.filter.Value()))
}

func (m *Model) graphTitle() string {
	if !m.have || len(m.snap.Tickets) == 0 {
		return "Graph"
	}
	g, i := m.graphFix()
	title := fmt.Sprintf("Graph %d/%d: %s", i+1, len(g.roots), g.roots[i].title)
	switch {
	case m.filtering:
		title += "   search: " + m.filter.Value() + "_"
	case m.query() != "":
		title += "   search: " + m.filter.Value()
	}
	return title
}

func (m *Model) followGraph(inner, w int) {
	g, i := m.graphFix()
	if i < 0 {
		return
	}
	n := g.roots[i].find(m.gsel)
	if n == nil {
		return
	}
	if n.top < m.gscroll {
		m.gscroll = n.top
	}
	if n.top+GRAPH_BOX_HEIGHT > m.gscroll+inner {
		m.gscroll = n.top + GRAPH_BOX_HEIGHT - inner
	}
	if n.left < m.hscroll {
		m.hscroll = n.left
	}
	if n.left+m.gbw > m.hscroll+w {
		m.hscroll = n.left + m.gbw - w
	}
}

func buildGraphModel(s Snapshot) *graphModel {
	byID := map[string]Ticket{}
	for _, t := range s.Tickets {
		byID[t.ID] = t
	}
	rootOf := map[string]string{}
	groups := map[string][]Ticket{}
	for _, t := range s.Tickets {
		k := rootKey(t, byID)
		rootOf[t.ID] = k
		groups[k] = append(groups[k], t)
	}
	sessions := append([]Session(nil), s.Sessions...)
	sort.SliceStable(sessions, func(i, j int) bool { return sessions[i].State != "ended" && sessions[j].State == "ended" })
	var keys []string
	seen := map[string]bool{}
	for _, x := range sessions {
		if len(groups[x.ID]) > 0 && !seen[x.ID] {
			keys, seen[x.ID] = append(keys, x.ID), true
		}
	}
	var rest []string
	for k := range groups {
		if !seen[k] && k != "" {
			rest = append(rest, k)
		}
	}
	sort.Strings(rest)
	keys = append(keys, rest...)
	if len(groups[""]) > 0 {
		keys = append(keys, "")
	}
	g := &graphModel{}
	for _, k := range keys {
		sub := make([]Ticket, len(groups[k]))
		for i, t := range groups[k] {
			var deps []string
			for _, d := range t.Deps {
				if rootOf[d] == k {
					deps = append(deps, d)
				}
			}
			t.Deps = deps
			sub[i] = t
		}
		nodes := graphTree(Snapshot{At: s.At, Tickets: sub, Sessions: s.Sessions})
		describeGraph(nodes, s)
		r := graphRoot{key: k, nodes: nodes, title: rootTitle(k, sessions, nodes)}
		var walk func(ns []*graphNode)
		walk = func(ns []*graphNode) {
			for _, n := range ns {
				if !n.again {
					r.flat = append(r.flat, n)
				}
				walk(n.kids)
			}
		}
		walk(nodes)
		g.roots = append(g.roots, r)
	}
	return g
}

func rootKey(t Ticket, byID map[string]Ticket) string {
	seen := map[string]bool{}
	cur := t
	for range GRAPH_OWNER_DEPTH {
		id, worker := strings.CutPrefix(cur.Owner, constants.SESSION_RUN_PREFIX)
		if !worker {
			return cur.Owner
		}
		p, ok := byID[id]
		if !ok {
			return cur.Owner
		}
		if seen[id] {
			return ""
		}
		seen[id], cur = true, p
	}
	return ""
}

func rootTitle(key string, sessions []Session, nodes []*graphNode) string {
	if key == "" {
		return "no orchestrator"
	}
	for _, x := range sessions {
		if x.ID == key {
			title := sessionLabel(x) + " " + sessionName(x)
			if len(nodes) > 0 && nodes[0].outcome != "" {
				title += " · " + nodes[0].outcome
			}
			return title
		}
	}
	return key
}

func (r graphRoot) find(key string) *graphNode {
	for _, n := range r.flat {
		if n.row.key == key {
			return n
		}
	}
	return nil
}

func (r graphRoot) first() string {
	if len(r.flat) == 0 {
		return ""
	}
	return r.flat[0].row.key
}

func placeGraph(n *graphNode, top, left, bw int) {
	n.top, n.left = top, left
	for _, k := range n.kids {
		placeGraph(k, top+k.rel, left+bw+GRAPH_GAP+k.col*(bw+GRAPH_GRID_GAP), bw)
	}
}
