package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
)

func (m *Model) paneBox(p pane, w, h int) []string {
	title := paneTitles[p]
	if p != paneHealth {
		title += fmt.Sprintf(" (%d)", ticketCount(m.list(p)))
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
		if hint := m.finishedHint(p); hint != "" {
			return []string{m.theme.Muted(" nothing active"), m.theme.Muted(" " + hint)}
		}
		return []string{m.theme.Muted(" none")}
	}
	var out []string
	rowCap := inner
	if p == paneAgents && inner > 1 {
		out = append(out, m.agentsSummary(l, w))
		rowCap--
	}
	idx := m.index(p)
	off := 0
	if len(l) > rowCap {
		off = min(max(idx-rowCap/2, 0), len(l)-rowCap)
		if idx >= 0 && idx == lastTicketRow(l) {
			off = min(idx, len(l)-rowCap)
		}
	}
	for i := off; i < len(l) && i < off+rowCap; i++ {
		if l[i].session {
			out = append(out, m.sessionLine(l[i], w))
		} else {
			out = append(out, m.ticketLine(l[i], p, i == idx, w))
		}
	}
	return out
}

func (m *Model) sessionLine(r row, w int) string {
	word, tok := Label(r.State)
	left := fit("  "+r.Role+"  "+r.ID, w-2-strWidth(word), m.theme.glyphs().ell)
	return left + " " + m.theme.Paint(tok, word)
}

func (m *Model) ticketLine(t row, p pane, current bool, w int) string {
	g := m.theme.glyphs()
	word, tok := Label(t.State)
	mark := " "
	if current && (m.focus == p || m.focus == paneHealth) {
		mark = g.sel
	}
	name := t.Name
	if name == "" {
		name = t.ID
	}
	line := mark + " " + t.prefix + m.theme.Paint(tok, pad(word, 5)) + " "
	if aw, at := ActivityLabel(t.Activity); aw != "" && w >= activityMinWidth {
		line += m.theme.Paint(at, pad(aw, 7)) + " "
	}
	room := w - strWidth(t.prefix)
	meta := rowMeta(t.Ticket, name, room, g.ell, m.snap.At)
	if t.prefix != "" && t.Role != "" {
		long := t.Role + "  " + name
		longMeta := rowMeta(t.Ticket, long, room, g.ell, m.snap.At)
		used := strWidth(line + long)
		if longMeta != "" {
			used += 1 + strWidth(longMeta)
		}
		if used <= w-1 && (longMeta != "" || meta == "") {
			name, meta = long, longMeta
		}
	}
	line += name
	if meta != "" {
		line = fit(line, w-1-strWidth(meta), g.ell) + " " + m.theme.Muted(meta)
	}
	if current && m.focus == p {
		return m.theme.Paint("FOCUS", mark) + line[len(mark):]
	}
	return line
}

func (m *Model) agentsSummary(rs []row, w int) string {
	counts := map[string]int{}
	for _, t := range rs {
		if t.session {
			continue
		}
		word, _ := Label(t.State)
		counts[word]++
	}
	var parts []string
	for _, k := range []string{"RUN", "WAIT", "HOLD", "FAIL", "DONE", "DROP", "STALE"} {
		if counts[k] > 0 {
			parts = append(parts, m.theme.Paint(k, fmt.Sprintf("%d %s", counts[k], k)))
		}
	}
	if hint := m.finishedHint(paneAgents); hint != "" {
		parts = append(parts, m.theme.Muted(hint))
	}
	return fit(" "+strings.Join(parts, " "+m.dot()+" "), w, m.theme.glyphs().ell)
}

func (m *Model) finishedHint(p pane) string {
	if p != paneAgents || m.showAll || strings.TrimSpace(m.filter.Value()) != "" {
		return ""
	}
	n := 0
	for _, t := range m.snap.Tickets {
		if terminalState(t.State) {
			n++
		}
	}
	if n == 0 {
		return ""
	}
	return fmt.Sprintf("a show finished (%d)", n)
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
	for _, k := range []string{"RUN", "WAIT", "HOLD", "FAIL", "DONE", "DROP", "STALE"} {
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
	if u := m.usageParts(); len(u) > 0 {
		lines = append(lines, " usage "+strings.Join(u, " "+m.dot()+" "))
	}
	if m.snap.Advisor != "" && m.snap.Advisor != "off" {
		lines = append(lines, " advisor "+m.snap.Advisor)
	}
	return lines
}

func (m *Model) usageParts() []string {
	var out []string
	ceil := map[string]int{}
	for _, q := range m.snap.Quota {
		ceil[q.Provider] = q.Ceiling
	}
	for _, u := range m.snap.Usage {
		if u.Off || u.Tokens == 0 && !u.Known {
			continue
		}
		if u.Known {
			out = append(out, u.Provider+" "+m.theme.Paint(Severity(u.Percent, ceil[u.Provider]), fmt.Sprintf("%d%%", u.Percent)))
			continue
		}
		out = append(out, u.Provider+" "+m.theme.Muted(fmt.Sprintf("%dtok", u.Tokens)))
	}
	return out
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

func ticketCount(rs []row) int {
	n := 0
	for _, r := range rs {
		if !r.session {
			n++
		}
	}
	return n
}

func lastTicketRow(rs []row) int {
	for i := len(rs) - 1; i >= 0; i-- {
		if !rs[i].session {
			return i
		}
	}
	return -1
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

func rowMeta(t Ticket, name string, w int, ell string, ref time.Time) string {
	elapsed := ticketElapsed(t, ref)
	reserve := 0
	if elapsed != "" {
		reserve = strWidth(elapsed) + 1
	}
	spec := rowSpecFor(t, name, w-reserve, ell)
	switch {
	case spec != "" && elapsed != "":
		return spec + " " + elapsed
	case spec != "":
		return spec
	case elapsed != "" && w-1-strWidth(elapsed) >= 12:
		return elapsed
	default:
		return ""
	}
}

func ticketElapsed(t Ticket, ref time.Time) string {
	if ref.IsZero() {
		return ""
	}
	base := t.StartedAt
	if base.IsZero() {
		base = t.UpdatedAt
	}
	if base.IsZero() {
		return ""
	}
	return shortDur(max(ref.Sub(base), 0))
}

func shortDur(d time.Duration) string {
	d = d.Round(time.Second)
	switch {
	case d < time.Minute:
		return fmt.Sprintf("%ds", int(d.Seconds()))
	case d < time.Hour:
		return fmt.Sprintf("%dm", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd", int(d.Hours())/24)
	}
}
