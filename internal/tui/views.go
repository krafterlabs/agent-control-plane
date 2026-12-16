package tui

import (
	"fmt"
	"sort"
)

func (m *Model) altView(w, h int) []string {
	var title string
	var lines []string
	switch m.view {
	case VIEW_GRAPH:
		title, lines = "Graph: each ticket under what it waits for", m.graphLines()
	case VIEW_SETUP:
		title, lines = "Setup: is ACP injected into each app?", m.setupLines()
	default:
		title, lines = "Config", m.configLines()
	}
	inner := max(h-2, 1)
	m.scroll = min(m.scroll, max(len(lines)-inner, 0))
	lines = lines[m.scroll:]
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
		return []string{m.theme.Muted(" No tickets yet.")}
	}
	byID := map[string]Ticket{}
	for _, t := range m.snap.Tickets {
		byID[t.ID] = t
	}
	kids := map[string][]branch{}
	var roots []Ticket
	sorted := append([]Ticket(nil), m.snap.Tickets...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Layer != sorted[j].Layer {
			return sorted[i].Layer < sorted[j].Layer
		}
		return sorted[i].ID < sorted[j].ID
	})
	for _, t := range sorted {
		parent := ""
		for _, d := range t.Deps {
			if p, ok := byID[d]; ok && p.Layer < t.Layer {
				parent = d
				break
			}
		}
		if parent == "" && len(t.Deps) > 0 {
			if _, ok := byID[t.Deps[0]]; ok && t.Deps[0] != t.ID && t.Layer == 0 && len(byID[t.Deps[0]].Deps) == 0 {
				parent = t.Deps[0]
			}
		}
		if parent == "" {
			roots = append(roots, t)
		} else {
			kids[parent] = append(kids[parent], branch{row: ticketRow(t)})
		}
	}
	var grow func(id string, depth int) []branch
	grow = func(id string, depth int) []branch {
		out := kids[id]
		if depth < len(byID) {
			for i := range out {
				out[i].kids = grow(out[i].row.ID, depth+1)
			}
		}
		return out
	}
	var rows []row
	for _, t := range roots {
		rows = append(rows, ticketRow(t))
		rows = appendKids(rows, grow(t.ID, 0), nil, m.theme.glyphs())
	}
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		word, tok := Label(r.State)
		name := r.Name
		if name == "" {
			name = r.Role
		}
		line := " " + r.prefix + m.theme.Paint(tok, pad(word, 5)) + " " + name + "  " + m.theme.Muted(r.ID)
		if len(r.Deps) > 1 {
			line += m.theme.Muted(fmt.Sprintf("  (waits for %d tickets)", len(r.Deps)))
		}
		out = append(out, line)
	}
	return out
}

func (m *Model) setupLines() []string {
	if !m.have {
		return []string{m.theme.Muted(" loading...")}
	}
	if len(m.snap.Apps) == 0 {
		return []string{m.theme.Muted(" Could not read the installation. Run: acp doctor")}
	}
	f := func(app, cli, roles, skills, hooks string) string {
		return " " + pad(app, 13) + " " + cli + " " + pad(roles, 6) + "  " + pad(skills, 7) + "  " + hooks
	}
	out := []string{"", m.theme.Muted(f("APP", pad("CLI", 12), "ROLES", "SKILLS", "HOOKS"))}
	for _, a := range m.snap.Apps {
		cli := m.theme.Paint("RUN", pad("ready", 12))
		if !a.Found {
			cli = m.theme.Paint("HOLD", pad("not on PATH", 12))
		}
		out = append(out, f(appName(a.Name), cli, a.Roles, a.Skills, a.Hooks))
	}
	for _, in := range m.snap.Installed {
		out = append(out, "", " Installed: "+in.Status+" "+in.Version+"   This acp: "+m.versionLabel())
	}
	return append(out, "",
		" ROLES   the acp-* agent definitions that app can use",
		" SKILLS  the acp-driver skill that teaches the app to take and report tickets",
		" HOOKS   what lets ACP see sub-agents and whether an agent is busy",
		"",
		" Something missing or out of date? Preview with  acp setup -g --plan  then run  acp setup -g")
}

func (m *Model) configLines() []string {
	if !m.have {
		return []string{m.theme.Muted(" loading...")}
	}
	var out []string
	out = append(out, m.theme.Paint("FOCUS", " Which profile each role runs on"))
	if len(m.snap.Routes) == 0 {
		out = append(out, m.theme.Muted("   (none)"))
	} else {
		for _, r := range m.snap.Routes {
			out = append(out, fmt.Sprintf("   %-12s %-8s %s", r.Role, r.Band, r.Profiles))
		}
	}
	out = append(out, m.theme.Muted("   Change with: acp config edit   Add a role with: acp roles add"))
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
		out = append(out, "", m.theme.Paint("FOCUS", " Quota"))
		for _, q := range m.snap.Quota {
			v := m.theme.Muted("not recorded")
			switch {
			case q.Off:
				v = m.theme.Muted("off")
			case q.Known:
				v = m.theme.Paint(Severity(q.Percent, q.Ceiling), fmt.Sprintf("%d%%", q.Percent))
			}
			out = append(out, "   "+pad(q.Provider, 10)+" "+v)
		}
		out = append(out, m.theme.Muted("   Record one with: acp quota record claude 47"))
	}
	return out
}
