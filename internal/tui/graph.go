package tui

import (
	"sort"
	"strings"
)

func (m *Model) graphLines(w int) []string {
	if !m.have {
		return []string{m.theme.Muted(" loading...")}
	}
	if len(m.snap.Tickets) == 0 {
		return []string{m.theme.Muted(" No tickets yet. They appear here as agents delegate work.")}
	}
	if m.graph != nil && m.graphW == w {
		return m.graph
	}
	roots := graphTree(m.snap)
	depth := 0
	for _, n := range roots {
		depth = max(depth, n.depth())
	}
	bw := min(max((w-(depth-1)*GRAPH_GAP)/depth, GRAPH_BOX_MIN), GRAPH_BOX_MAX)
	var out []string
	for _, n := range roots {
		out = append(out, m.drawNode(n, bw)...)
	}
	m.graph, m.graphW, m.graphMax = out, w, 0
	for _, l := range out {
		m.graphMax = max(m.graphMax, strWidth(l))
	}
	return out
}

func graphTree(s Snapshot) []*graphNode {
	f := newForest(s.Tickets, s.Sessions)
	byID := map[string]Ticket{}
	for _, t := range s.Tickets {
		byID[t.ID] = t
	}
	kids := map[string][]Ticket{}
	var loose []Ticket
	for _, t := range s.Tickets {
		parents := 0
		for _, d := range t.Deps {
			if p, ok := byID[d]; ok && p.Layer < t.Layer {
				kids[ticketKey(d)] = append(kids[ticketKey(d)], t)
				parents++
			}
		}
		switch {
		case parents > 0:
		case f.parent[t.ID] != "":
			kids[f.parent[t.ID]] = append(kids[f.parent[t.ID]], t)
		default:
			loose = append(loose, t)
		}
	}
	for _, ts := range kids {
		liveTicketsFirst(ts)
	}
	liveTicketsFirst(loose)
	drawn := map[string]bool{}
	var build func(t Ticket) *graphNode
	build = func(t Ticket) *graphNode {
		n := &graphNode{row: ticketRow(t)}
		if drawn[t.ID] {
			n.again = true
			return n
		}
		drawn[t.ID] = true
		for _, k := range kids[ticketKey(t.ID)] {
			n.kids = append(n.kids, build(k))
		}
		return n
	}
	sessions := append([]Session(nil), s.Sessions...)
	sort.SliceStable(sessions, func(i, j int) bool { return sessions[i].State != "ended" && sessions[j].State == "ended" })
	var roots []*graphNode
	for _, x := range sessions {
		owned := kids[sessionKey(x.ID)]
		if len(owned) == 0 {
			continue
		}
		n := &graphNode{row: sessionRow(x)}
		for _, t := range owned {
			n.kids = append(n.kids, build(t))
		}
		roots = append(roots, n)
	}
	for _, t := range loose {
		roots = append(roots, build(t))
	}
	for _, t := range s.Tickets {
		if !drawn[t.ID] {
			roots = append(roots, build(t))
		}
	}
	return roots
}

func liveTicketsFirst(ts []Ticket) {
	sort.SliceStable(ts, func(i, j int) bool { return !terminalState(ts[i].State) && terminalState(ts[j].State) })
}

func (n *graphNode) depth() int {
	d := 0
	for _, k := range n.kids {
		d = max(d, k.depth())
	}
	return d + 1
}

func (m *Model) drawNode(n *graphNode, bw int) []string {
	box := m.graphBox(n, bw)
	if len(n.kids) == 0 {
		return box
	}
	var right []string
	arrows := map[int]int{}
	for i, k := range n.kids {
		arrows[len(right)+1] = i
		right = append(right, m.drawNode(k, bw)...)
	}
	last := 0
	for row := range arrows {
		last = max(last, row)
	}
	c := m.theme.connectors()
	out := make([]string, max(len(box), len(right)))
	for row := range out {
		left := strings.Repeat(" ", bw)
		if row < len(box) {
			left = box[row]
		}
		link := strings.Repeat(" ", GRAPH_GAP)
		i, isArrow := arrows[row]
		switch {
		case isArrow && len(n.kids) == 1:
			link = c.single
		case isArrow && i == 0:
			link = c.first
		case isArrow && row == last:
			link = c.last
		case isArrow:
			link = c.middle
		case row > 1 && row < last:
			link = c.rail
		}
		tail := ""
		if row < len(right) {
			tail = right[row]
		}
		out[row] = strings.TrimRight(left+m.theme.Muted(link)+tail, " ")
	}
	return out
}

func (m *Model) graphBox(n *graphNode, bw int) []string {
	g := m.theme.glyphs()
	c := m.theme.connectors()
	inner := bw - 2
	id, name := n.row.ID, n.row.Name
	if n.row.session {
		id, name = sessionLabel(n.row.sess), sessionName(n.row.sess)
	}
	if name == "" {
		name = n.row.Role
	}
	if n.again {
		name += "  (also above)"
	}
	title := fit(" "+id+" ", min(strWidth(id)+2, inner-1), g.ell)
	word, tok := Label(n.row.State)
	body := fit(" "+m.theme.Paint(tok, pad(word, 5))+"  "+name, inner, g.ell)
	return []string{
		m.theme.Muted(c.tl+g.h) + title + m.theme.Muted(strings.Repeat(g.h, max(inner-1-strWidth(title), 0))+c.tr),
		m.theme.Muted(g.v) + body + m.theme.Muted(g.v),
		m.theme.Muted(c.bl + strings.Repeat(g.h, inner) + c.br),
	}
}

func (t Theme) connectors() connectors {
	if t.ASCII {
		return connectors{"+", "+", "+", "+", "----->", "--+-->", "  +-->", "  `-->", "  |   "}
	}
	return connectors{"╭", "╮", "╰", "╯", "─────▶", "──┬──▶", "  ├──▶", "  └──▶", "  │   "}
}
