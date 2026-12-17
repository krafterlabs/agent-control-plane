package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"

	"acp/internal/constants"
)

func (m *Model) detailTitle() string {
	r, ok := m.selected()
	switch {
	case !ok:
		return "Detail"
	case r.session:
		return sessionLabel(r.sess) + " " + sessionName(r.sess)
	case r.Name == "":
		return r.ID + " " + r.Role
	}
	return r.ID + " " + r.Name
}

func (m *Model) detailLines(w, h int) []string {
	r, ok := m.selected()
	if !ok {
		return []string{m.theme.Muted(" Nothing selected. Esc goes back.")}
	}
	var lines []string
	text := m.sessionText(r.sess)
	if !r.session {
		lines = []string{m.tabBar(), ""}
		text = m.tabText(r.Ticket)
	} else {
		lines = []string{""}
	}
	var body []string
	keyed := r.session || detailTabs[m.tab] == "Status"
	for _, l := range strings.Split(text, "\n") {
		keyed = keyed && l != ""
		for _, x := range wrapLine(l, max(w-2, 1), keyed) {
			body = append(body, " "+x)
		}
	}
	room := max(h-len(lines), 1)
	m.scroll = min(m.scroll, max(len(body)-room, 0))
	body = body[m.scroll:]
	if len(body) > room {
		body = body[:room]
	}
	return append(lines, body...)
}

func (m *Model) ownerLabel(owner string) string {
	for _, s := range m.snap.Sessions {
		if s.ID != owner {
			continue
		}
		for _, t := range m.snap.Tickets {
			if t.ID == s.Ticket && t.Name != "" {
				return t.Name + " (" + t.ID + ")"
			}
		}
		return sessionName(s) + " (" + sessionLabel(s) + ")"
	}
	return orDash(owner)
}

func (m *Model) sessionText(s Session) string {
	role := s.Role
	if role == "" {
		role = "no role"
	}
	word, tok := Label(s.State)
	ls := []string{
		m.kv("Status", m.theme.Paint(tok, word)),
		m.kv("App", orDash(appName(s.App))),
		m.kv("Role", role),
		m.kv("Folder", orDash(s.Dir)),
	}
	if s.PID > 0 {
		ls = append(ls, m.kv("PID", fmt.Sprint(s.PID)))
	}
	ls = append(ls, m.kv("ACP id", s.ID))
	if n, ok := subsByParent(m.snap.Native)[s.ID]; ok {
		ls = append(ls, m.kv("Subs", fmt.Sprintf("%d running, %d finished, %d silent", running(n), n.Done, n.Stale)))
	}
	switch {
	case s.State != "live":
		ls = append(ls, "", "This agent is no longer running.")
	case s.PID == 0:
	case s.Role == "":
		ls = append(ls, "", "This agent is running but ACP has given it no role.", "Press R to make it an orchestrator or a driver.")
	default:
		ls = append(ls, "", "Press R to change or remove its role.")
	}
	return strings.Join(ls, "\n")
}

func (m *Model) kv(k, v string) string { return m.theme.Muted(fmt.Sprintf("%-8s", k)) + " " + v }

func (m *Model) tabText(t Ticket) string {
	switch detailTabs[m.tab] {
	case "Status":
		word, tok := Label(t.State)
		reason := t.Reason
		if reason == "" {
			reason = "-"
		}
		ls := []string{
			m.kv("State", m.theme.Paint(tok, word)+" "+m.theme.Paint(tok, stageMeter(t.State))+" "+t.State),
			m.kv("Reason", reason),
			m.kv("Role", orDash(t.Role)),
			m.kv("App", orDash(appName(t.Provider))),
			m.kv("Model", orDash(t.Model)),
			m.kv("Effort", orDash(t.Effort)),
			m.kv("Profile", orDash(t.Profile)),
			m.kv("Owner", m.ownerLabel(t.Owner)),
			m.kv("Scope", orDash(t.Scope)),
			m.kv("Attempt", orDash(t.Attempt)+fmt.Sprintf(" %s generation %d", m.dot(), t.Generation)),
			m.kv("Started", relOrDash(t.StartedAt, m.snap.At)),
			m.kv("Updated", relOrDash(t.UpdatedAt, m.snap.At)),
		}
		if t.Activity.State != "" {
			ls = append(ls[:2], append([]string{m.kv("Activity", m.activityLine(t))}, ls[2:]...)...)
		}
		if n, ok := subsByParent(m.snap.Native)[constants.SESSION_RUN_PREFIX+t.ID]; ok {
			ls = append(ls, m.kv("Subs", fmt.Sprintf("%s %s %s %s %s",
				m.theme.Paint("RUN", fmt.Sprintf("%d running", running(n))), m.dot(),
				m.theme.Paint("DONE", fmt.Sprintf("%d finished", n.Done)), m.dot(),
				m.theme.Paint("STALE", fmt.Sprintf("%d silent", n.Stale)))))
		}
		if terminalState(t.State) && !t.StartedAt.IsZero() && t.UpdatedAt.After(t.StartedAt) {
			ls = append(ls, m.kv("Took", shortDur(t.UpdatedAt.Sub(t.StartedAt))))
		}
		if d, ok := m.loaded[t.ID]; ok {
			for _, sec := range []struct{ title, body string }{{"Task", d.Task}, {"Report", d.Report}} {
				if strings.TrimSpace(sec.body) != "" {
					ls = append(ls, "", m.theme.Muted(sec.title), strings.TrimSpace(sec.body))
				}
			}
		}
		return strings.Join(ls, "\n")
	case "Output":
		if e, ok := m.loadErr[t.ID]; ok {
			return "Could not load: " + e
		}
		d, ok := m.loaded[t.ID]
		if !ok {
			return "loading..."
		}
		if d.OutputErr != "" {
			return noOutput(t, d)
		}
		if strings.TrimSpace(d.Output) == "" {
			return "(no output yet)"
		}
		return d.Output
	case "Deps":
		var ls []string
		if len(t.Deps) > 0 {
			ls = append(ls, "Waits for:")
			ls = append(ls, m.depTree(t.Deps, 1, map[string]bool{t.ID: true})...)
		}
		if strings.Contains(t.Reason, "write scope overlaps") {
			ls = append(ls, "Lease blocker: "+t.Reason)
		}
		var blocks []string
		for _, o := range m.snap.Tickets {
			for _, d := range o.Deps {
				if d == t.ID {
					word, tok := Label(o.State)
					blocks = append(blocks, "  "+o.ID+" "+m.theme.Paint(tok, word)+" "+o.State)
				}
			}
		}
		if len(blocks) > 0 {
			ls = append(ls, "Blocks:")
			ls = append(ls, blocks...)
		}
		if len(ls) == 0 {
			return "No dependencies."
		}
		return strings.Join(ls, "\n")
	default:
		if e, ok := m.loadErr[t.ID]; ok {
			return "Could not load: " + e
		}
		d, ok := m.loaded[t.ID]
		if !ok {
			return "loading..."
		}
		if len(d.Log) == 0 {
			return "(no events)"
		}
		return strings.Join(d.Log, "\n")
	}
}

func (m *Model) depTree(ids []string, depth int, seen map[string]bool) []string {
	sorted := append([]string(nil), ids...)
	sort.Strings(sorted)
	var out []string
	for _, id := range sorted {
		var found *Ticket
		for i := range m.snap.Tickets {
			if m.snap.Tickets[i].ID == id {
				found = &m.snap.Tickets[i]
			}
		}
		pad := strings.Repeat("  ", depth)
		if found == nil {
			out = append(out, pad+id+" "+m.theme.Paint("FAIL", "MISSING")+" prerequisite not in ledger")
			continue
		}
		word, tok := Label(found.State)
		out = append(out, pad+id+" "+m.theme.Paint(tok, word)+" "+found.State)
		if seen[id] || depth >= 6 {
			continue
		}
		seen[id] = true
		out = append(out, m.depTree(found.Deps, depth+1, seen)...)
	}
	return out
}

func wrapLine(l string, w int, keyed bool) []string {
	const indent = 9
	if !keyed || w <= indent+8 || strWidth(l) <= w {
		return strings.Split(ansi.Wrap(l, w, ""), "\n")
	}
	out := strings.Split(ansi.Wrap(ansi.Cut(l, indent, strWidth(l)), w-indent, ""), "\n")
	for i := range out {
		if i == 0 {
			out[i] = ansi.Cut(l, 0, indent) + out[i]
		} else {
			out[i] = strings.Repeat(" ", indent) + out[i]
		}
	}
	return out
}

func noOutput(t Ticket, d Detail) string {
	var head string
	switch {
	case terminalState(t.State):
		head = "This worker has exited, so there is no live terminal to show."
	case t.State == "queued":
		head = "This ticket has not started yet, so there is no terminal to show."
	default:
		return "Could not read this worker's terminal: " + d.OutputErr
	}
	var reports []string
	for _, l := range d.Log {
		if _, rest, ok := strings.Cut(l, " report "); ok {
			reports = append(reports, rest)
		}
	}
	if len(reports) > 0 {
		head += "\n\nIts report:\n" + strings.Join(reports, "\n\n")
	}
	return head
}

func running(n SubSummary) int {
	c := 0
	for _, s := range n.Subs {
		if s.State == "running" {
			c++
		}
	}
	return c
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

func relOrDash(ts, ref time.Time) string {
	if ts.IsZero() {
		return "-"
	}
	if ref.IsZero() {
		return ts.UTC().Format("15:04:05 UTC")
	}
	return shortDur(max(ref.Sub(ts), 0)) + " ago"
}
