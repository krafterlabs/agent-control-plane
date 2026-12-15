package tui

import (
	"fmt"
	"sort"
	"strings"
)

func (m *Model) altView(w, h int) []string {
	title := "Graph (g or Esc to return)"
	var lines []string
	if m.view == "config" {
		title = "Config (c or Esc to return)"
		lines = m.configLines()
	} else {
		lines = m.graphLines()
	}
	inner := max(h-2, 1)
	if len(lines) > inner {
		lines = lines[:inner]
	}
	return m.theme.box(w, h, title, lines, true)
}

func (m *Model) graphLines() []string {
	if !m.have {
		return []string{m.theme.Muted(" loading...")}
	}
	if len(m.snap.Tickets) == 0 {
		return []string{m.theme.Muted(" No tickets in ledger.")}
	}
	type item struct {
		layer int
		t     Ticket
	}
	items := make([]item, 0, len(m.snap.Tickets))
	for _, t := range m.snap.Tickets {
		items = append(items, item{t.Layer, t})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].layer != items[j].layer {
			return items[i].layer < items[j].layer
		}
		return items[i].t.ID < items[j].t.ID
	})
	var out []string
	curLayer := -1
	for _, it := range items {
		if it.layer != curLayer {
			curLayer = it.layer
			out = append(out, m.theme.Paint("FOCUS", fmt.Sprintf(" Layer %d", curLayer)))
		}
		word, tok := Label(it.t.State)
		name := it.t.Name
		if name == "" {
			name = it.t.Role
		}
		line := "   " + m.theme.Paint(tok, pad(word, 5)) + " " + it.t.ID + " " + name
		if el := ticketElapsed(it.t, m.snap.At); el != "" {
			line += " " + m.theme.Muted(el)
		}
		if len(it.t.Deps) > 0 {
			line += " " + m.theme.Muted("<- "+strings.Join(it.t.Deps, ", "))
		}
		out = append(out, line)
	}
	return out
}

func (m *Model) configLines() []string {
	if !m.have {
		return []string{m.theme.Muted(" loading...")}
	}
	var out []string
	out = append(out, m.theme.Paint("FOCUS", " Routes"))
	if len(m.snap.Routes) == 0 {
		out = append(out, m.theme.Muted("   (none)"))
	} else {
		for _, r := range m.snap.Routes {
			out = append(out, fmt.Sprintf("   %-12s %-8s %s", r.Role, r.Band, r.Profiles))
		}
	}
	if len(m.snap.Installed) > 0 {
		out = append(out, "", m.theme.Paint("FOCUS", " Installed"))
		for _, in := range m.snap.Installed {
			ver := in.Version
			if ver == "" {
				ver = "-"
			}
			out = append(out, fmt.Sprintf("   %-10s %-10s %s", in.Host, in.Status, ver))
		}
	}
	if len(m.snap.Usage) > 0 {
		out = append(out, "", m.theme.Paint("FOCUS", " Usage"))
		for _, u := range m.snap.Usage {
			if u.Known {
				out = append(out, fmt.Sprintf("   %-10s %3d%% (%d tok)", u.Provider, u.Percent, u.Tokens))
			} else {
				out = append(out, fmt.Sprintf("   %-10s %d tok", u.Provider, u.Tokens))
			}
		}
	}
	if len(m.snap.Quota) > 0 {
		out = append(out, "", m.theme.Paint("FOCUS", " Providers"))
		for _, p := range m.quotaParts() {
			out = append(out, "   "+p)
		}
	}
	return out
}
