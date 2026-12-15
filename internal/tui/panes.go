package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func (m *Model) paneBox(p pane, w, h int) []string {
	title := paneTitles[p]
	if p != paneHealth {
		title += fmt.Sprintf(" (%d)", len(m.list(p)))
	}
	if m.filter.Value() != "" && p != paneHealth {
		title += " /" + m.filter.Value()
	}
	inner := h - 2
	var lines []string
	switch p {
	case paneHealth:
		lines = m.healthLines(w-2, inner)
		if len(lines) > inner && inner > 0 {
			lines = lines[1:]
		}
	default:
		lines = m.rows(p, w-2, inner)
	}
	return m.theme.box(w, h, title, lines, m.focus == p)
}

func (m *Model) rows(p pane, w, inner int) []string {
	l := m.list(p)
	if len(l) == 0 {
		if !m.have {
			return []string{m.theme.Muted(" loading...")}
		}
		return []string{m.theme.Muted(" none")}
	}
	idx := m.index(p)
	off := 0
	if len(l) > inner {
		off = min(max(idx-inner/2, 0), len(l)-inner)
	}
	g := m.theme.glyphs()
	var out []string
	for i := off; i < len(l) && i < off+inner; i++ {
		t := l[i]
		word, tok := Label(t.State)
		mark := " "
		if i == idx && (m.focus == p || m.focus == paneHealth) {
			mark = g.sel
		}
		name := t.Name
		if name == "" {
			name = t.ID
		}
		row := mark + " " + m.theme.Paint(tok, pad(word, 5)) + " " + name
		if spec := rowSpecFor(t, name, w, g.ell); spec != "" {
			row = fit(row, w-1-strWidth(spec), g.ell) + " " + m.theme.Muted(spec)
		}
		if i == idx && m.focus == p {
			out = append(out, m.theme.Paint("FOCUS", mark)+row[len(mark):])
		} else {
			out = append(out, row)
		}
	}
	return out
}

func (m *Model) healthLines(w, inner int) []string {
	if !m.have {
		return []string{m.theme.Muted(" waiting for first snapshot")}
	}
	counts := map[string]int{}
	for _, t := range m.snap.Tickets {
		w, _ := Label(t.State)
		counts[w]++
	}
	var parts []string
	for _, k := range []string{"RUN", "WAIT", "HOLD", "FAIL", "DONE", "STALE"} {
		if counts[k] > 0 {
			word, tok := k, k
			parts = append(parts, m.theme.Paint(tok, fmt.Sprintf("%d %s", counts[k], word)))
		}
	}
	if len(parts) == 0 {
		parts = []string{"idle"}
	}
	age := m.age()
	state := m.snap.Host + " " + m.dot() + " " + age
	if m.refreshErr != nil {
		state = m.theme.Paint("STALE", "STALE") + " " + m.snap.Host + " " + m.dot() + " last good " + age
	}
	lines := []string{" " + state}
	cur := ""
	for _, p := range parts {
		next := p
		if cur != "" {
			next = cur + " " + m.dot() + " " + p
		}
		if cur != "" && strWidth(next)+1 > w {
			lines = append(lines, " "+cur)
			cur = p
		} else {
			cur = next
		}
	}
	lines = append(lines, " "+cur)
	if m.snap.Degraded != "" {
		lines = append(lines, " "+m.theme.Paint("HOLD", "HOLD")+" "+m.snap.Degraded)
	}
	if q := m.quotaParts(); len(q) > 0 {
		if len(lines)+len(q) <= inner {
			for _, p := range q {
				lines = append(lines, " "+p)
			}
		} else {
			lines = append(lines, " quota "+strings.Join(q, " "+m.dot()+" "))
		}
	}
	if m.snap.Advisor != "" && m.snap.Advisor != "off" {
		lines = append(lines, " advisor "+m.snap.Advisor)
	}
	return lines
}

func (m *Model) quotaParts() []string {
	var out []string
	for _, q := range m.snap.Quota {
		if q.Off {
			out = append(out, q.Provider+" "+m.theme.Muted("off"))
			continue
		}
		if !q.Known {
			out = append(out, q.Provider+" "+m.theme.Muted("Unknown"))
			continue
		}
		out = append(out, q.Provider+" "+m.theme.Paint(Severity(q.Percent, q.Ceiling), fmt.Sprintf("%d%%", q.Percent)))
	}
	return out
}

func rowSpec(t Ticket, budget int, ell string) string {
	if t.Provider == "" || budget < strWidth(t.Provider) {
		return ""
	}
	eff := ""
	if t.Effort != "" {
		eff = " " + t.Effort
	}
	if t.Model == "" {
		if strWidth(t.Provider+eff) <= budget {
			return t.Provider + eff
		}
		return t.Provider
	}
	head := t.Provider + "/"
	if full := head + t.Model + eff; strWidth(full) <= budget {
		return full
	}
	for _, e := range []string{eff, ""} {
		if room := budget - strWidth(head+e); room >= 2 {
			return head + ansi.Truncate(t.Model, room, ell) + e
		}
	}
	return t.Provider
}

func rowSpecFor(t Ticket, name string, w int, ell string) string {
	spec := rowSpec(t, w-1-8-strWidth(name), ell)
	if t.Model == "" && t.Effort == "" || spec != "" && (t.Effort == "" || strings.HasSuffix(spec, t.Effort)) {
		return spec
	}
	return rowSpec(t, w-1-8-min(strWidth(name), 10), ell)
}
