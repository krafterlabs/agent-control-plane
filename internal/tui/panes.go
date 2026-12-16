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
		lines = append(lines, m.theme.Muted(c.line(m.theme.glyphs().ell, " ", "STATUS  AGENT", "ROLE", "APP", "MODEL", "AGE")))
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
	return fit(" "+strings.Join(parts, " "), w, m.theme.glyphs().ell)
}

func (m *Model) countIn(bucket string) int {
	n := 0
	for _, t := range m.snap.Tickets {
		if inBucket(t.State, bucket) {
			n++
		}
	}
	for _, s := range m.snap.Sessions {
		if s.Ticket == "" && (bucket == BUCKET_ALL || bucket == BUCKET_ACTIVE && s.State == "live") {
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
	c.name = w - 3
	for _, x := range []int{c.role, c.app, c.model, c.age} {
		if x > 0 {
			c.name -= x + 2
		}
	}
	c.name = max(c.name, 8)
	return c
}

func (c columns) line(ell, mark, name, role, app, model, age string) string {
	out := mark + " " + fit(name, c.name, ell)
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
	if r.session {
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
	return c.line(m.theme.glyphs().ell, mark, name, role, appName(r.Provider), model, age)
}

func sessionName(s Session) string {
	if s.Dir != "" {
		return filepath.Base(s.Dir)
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
		parts = append(parts, "quota "+strings.Join(q, " "+m.dot()+" "))
	} else if len(m.snap.Quota) > 0 {
		parts = append(parts, m.theme.Muted("quota not recorded (acp quota record claude 47)"))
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
		if q.Off || !q.Known {
			continue
		}
		out = append(out, q.Provider+" "+m.theme.Paint(Severity(q.Percent, q.Ceiling), fmt.Sprintf("%d%%", q.Percent)))
	}
	return out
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
