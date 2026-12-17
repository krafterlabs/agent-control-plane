package tui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"acp/internal/constants"
)

func (m *Model) listBox(w, h int) []string {
	inner := h - 2
	lines := []string{m.bucketLine(w - 2)}
	l := m.list()
	switch {
	case !m.have:
		lines = append(lines, "", m.theme.Muted(" loading..."))
	case len(l) == 0:
		lines = append(lines, "")
		for _, s := range m.emptyLines() {
			lines = append(lines, m.theme.Muted(" "+s))
		}
	default:
		c := columnsFor(w - 2)
		lines = append(lines, m.theme.Muted(c.line(m.theme.glyphs().ell, " ", "ID", "STATUS  AGENT", "ROLE", "APP", "MODEL", "AGE")))
		room := max(inner-len(lines), 1)
		idx := m.index()
		off := 0
		if len(l) > room {
			off = min(max(idx-room/2, 0), len(l)-room)
		}
		for i := off; i < len(l) && i < off+room; i++ {
			lines = append(lines, m.rowLine(l[i], c, i == idx))
		}
	}
	title := "Agents"
	if q := m.filter.Value(); q != "" {
		title += "  /" + q
	}
	return m.theme.box(w, h, title, lines, !m.detail)
}

func (m *Model) emptyLines() []string {
	switch {
	case m.filter.Value() != "":
		return []string{"Nothing matches. Esc clears the filter."}
	case len(m.snap.Tickets) == 0:
		return []string{"No agents yet.", "Start Claude Code, Codex or Gemini and it appears here.", "Delegate work with: acp launch ROLE --text ..."}
	case m.bucket == BUCKET_ACTIVE:
		return []string{"Nothing is running right now.", "Use the right arrow to see Done, Dropped and Failed."}
	}
	return []string{"No tickets here. Left and right arrows switch the list."}
}

func (m *Model) bucketLine(w int) string {
	var parts []string
	for _, b := range BUCKETS {
		n := m.countIn(b.key)
		s := fmt.Sprintf(" %s %d ", b.title, n)
		if b.key == m.bucket {
			s = m.theme.Paint("FOCUS", "["+strings.TrimSpace(s)+"]")
		}
		parts = append(parts, s)
	}
	line := " " + strings.Join(parts, " ")
	if n := m.runningAgents(); n > 0 {
		line += "   " + m.theme.Paint("RUN", plural(n, "agent")+" running")
	}
	return fit(line, w, m.theme.glyphs().ell)
}

func (m *Model) countIn(bucket string) int {
	n := 0
	for _, t := range m.snap.Tickets {
		if inBucket(t.State, bucket) {
			n++
		}
	}
	return n
}

func (m *Model) runningAgents() int {
	n := 0
	for _, s := range m.snap.Sessions {
		if s.Ticket == "" && s.State == "live" {
			n++
		}
	}
	return n
}

func columnsFor(w int) columns {
	c := columns{age: 4}
	if w >= 72 {
		c.app = 11
	}
	if w >= 100 {
		c.role = 12
	}
	if w >= 126 {
		c.model = 14
	}
	if w >= 96 {
		c.id = 11
	}
	c.name = w - 3
	for _, x := range []int{c.id, c.role, c.app, c.model, c.age} {
		if x > 0 {
			c.name -= x + 2
		}
	}
	c.name = max(c.name, 8)
	return c
}

func (c columns) line(ell, mark, id, name, role, app, model, age string) string {
	out := mark + " "
	if c.id > 0 {
		out += fit(id, c.id, ell) + "  "
	}
	out += fit(name, c.name, ell)
	for _, x := range []struct {
		w int
		s string
	}{{c.role, role}, {c.app, app}, {c.model, model}, {c.age, age}} {
		if x.w > 0 {
			out += "  " + fit(x.s, x.w, ell)
		}
	}
	return out
}

func (m *Model) rowLine(r row, c columns, current bool) string {
	if r.note != "" {
		return "  " + m.theme.Muted(r.prefix+r.note)
	}
	mark := " "
	if current {
		mark = m.theme.Paint("FOCUS", m.theme.glyphs().sel)
	}
	word, tok := Label(r.State)
	name := r.prefix + m.theme.Paint(tok, pad(word, 5)) + "  "
	role, age := orDash(r.Role), ticketElapsed(r.Ticket, m.snap.At)
	id := r.ID
	if r.session {
		id = sessionLabel(r.sess)
		name += sessionName(r.sess)
		if r.Role == "" {
			role = "no role"
		}
	} else {
		label := r.Name
		if label == "" {
			label = r.ID
		}
		name += label
		if aw, at := ActivityLabel(r.Activity); aw != "" && r.Activity.State != constants.ACTIVITY_UNKNOWN {
			name += "  " + m.theme.Paint(at, aw)
		}
	}
	if c.role == 0 && r.session {
		name += "  " + role
	}
	model := r.Model
	if model != "" && r.Effort != "" {
		model += " " + r.Effort
	}
	return c.line(m.theme.glyphs().ell, mark, m.theme.Muted(id), name, role, appName(r.Provider), model, age)
}

func sessionName(s Session) string {
	switch {
	case s.Dir != "":
		return filepath.Base(s.Dir)
	case s.App != "":
		return appName(s.App)
	}
	return "agent"
}

func sessionLabel(s Session) string {
	if s.PID > 0 {
		return fmt.Sprintf("pid %d", s.PID)
	}
	if rest, ok := strings.CutPrefix(s.ID, "ext-"); ok {
		if pid, _, _ := strings.Cut(rest, "-"); pid != "" && strings.Trim(pid, "0123456789") == "" {
			return "pid " + pid
		}
	}
	return s.ID
}

func (m *Model) statusLine(w int) string {
	if !m.have {
		return fit(m.theme.Muted(" waiting for first snapshot"), w, "")
	}
	var parts []string
	if m.refreshErr != nil {
		parts = append(parts, m.theme.Paint("STALE", "STALE")+" refresh failed, last good "+m.age())
	}
	if m.snap.Degraded != "" {
		parts = append(parts, m.theme.Paint("HOLD", "HOLD")+" "+m.snap.Degraded)
	}
	if q := m.quotaParts(); len(q) > 0 {
		parts = append(parts, "limits "+strings.Join(q, " "+m.dot()+" "))
	}
	if u := m.usageParts(); len(u) > 0 {
		parts = append(parts, "usage "+strings.Join(u, " "+m.dot()+" "))
	}
	if m.snap.Advisor != "" && m.snap.Advisor != "off" {
		parts = append(parts, "advisor "+m.snap.Advisor)
	}
	return fit(" "+strings.Join(parts, "   "), w, m.theme.glyphs().ell)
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
		switch {
		case q.Off:
		case !q.Known:
			out = append(out, q.Provider+" "+m.theme.Muted("no reading"))
		default:
			out = append(out, q.Provider+" "+m.quotaWindows(q, " "))
		}
	}
	return out
}

func (m *Model) quotaWindows(q QuotaEntry, sep string) string {
	pct := func(p int) string { return m.theme.Paint(Severity(p, q.Ceiling), fmt.Sprintf("%d%%", p)) }
	if len(q.Windows) == 0 {
		return pct(q.Percent)
	}
	var out []string
	for _, w := range q.Windows {
		part := w.Label + " " + pct(w.Percent)
		if left := w.Resets.Sub(m.snap.At); !w.Resets.IsZero() && !m.snap.At.IsZero() && left > 0 {
			if sep == " " {
				part += m.theme.Muted(" (" + shortDur(left) + ")")
			} else {
				part += m.theme.Muted(" resets in " + shortDur(left))
			}
		}
		out = append(out, part)
	}
	line := strings.Join(out, sep)
	if !q.RecordedAt.IsZero() && m.snap.At.Sub(q.RecordedAt) > QUOTA_OLD_AFTER {
		line += m.theme.Muted(" (" + relOrDash(q.RecordedAt, m.snap.At) + ")")
	}
	return line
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
