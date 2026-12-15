package tui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"acp/internal/constants"
)

func (m *Model) detailTitle() string {
	if t, ok := m.selected(); ok {
		n := t.Name
		if n == "" {
			n = t.Role
		}
		return t.ID + " " + n
	}
	return "Detail"
}

func (m *Model) detailLines(w, h int) []string {
	t, ok := m.selected()
	if !ok {
		msg := " Select a ticket"
		if !m.have {
			msg = " loading..."
		} else if len(m.snap.Tickets) == 0 {
			msg = " No tickets yet. Launch work with: acp launch ROLE --text ..."
		}
		return []string{m.theme.Muted(msg)}
	}
	lines := []string{m.tabBar(), ""}
	for _, l := range strings.Split(m.tabText(t), "\n") {
		lines = append(lines, " "+l)
	}
	if len(lines) > h {
		lines = lines[:h]
	}
	return lines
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
			m.kv("Provider", orDash(t.Provider)),
			m.kv("Model", orDash(t.Model)),
			m.kv("Effort", orDash(t.Effort)),
			m.kv("Profile", orDash(t.Profile)),
			m.kv("Owner", orDash(t.Owner)),
			m.kv("Scope", orDash(t.Scope)),
			m.kv("Attempt", orDash(t.Attempt)+fmt.Sprintf(" %s generation %d", m.dot(), t.Generation)),
			m.kv("Started", relOrDash(t.StartedAt, m.snap.At)),
			m.kv("Updated", relOrDash(t.UpdatedAt, m.snap.At)),
		}
		if t.Activity.State != "" {
			ls = append(ls[:2], append([]string{m.kv("Activity", m.activityLine(t))}, ls[2:]...)...)
		}
		for _, n := range m.snap.Native {
			if n.Parent == "run-"+t.ID {
				nativeLine := fmt.Sprintf("%s %s %s %s %s (%s)",
					m.theme.Paint("RUN", fmt.Sprintf("%d running", n.Running)), m.dot(),
					m.theme.Paint("DONE", fmt.Sprintf("%d done", n.Done)), m.dot(),
					m.theme.Paint("STALE", fmt.Sprintf("%d stale", n.Stale)), n.Source)
				ls = append(ls, m.kv("Native", nativeLine))
			}
		}
		return strings.Join(ls, "\n")
	case "Output":
		if e, ok := m.loadErr[t.ID]; ok {
			return "Unknown: " + e
		}
		d, ok := m.loaded[t.ID]
		if !ok {
			return "loading..."
		}
		if d.OutputErr != "" {
			return "Unknown: " + d.OutputErr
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
			return "Unknown: " + e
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
	return fmt.Sprintf("%s ago", max(ref.Sub(ts), 0).Round(time.Second))
}

func (m *Model) activityLine(t Ticket) string {
	word, tok := ActivityLabel(t.Activity)
	src := "no signal yet"
	switch {
	case t.Activity.Heuristic:
		src = "heuristic from pane text"
	case t.Activity.Source == constants.ACTIVITY_SOURCE_HOOK:
		src = "provider hook, " + relOrDash(t.Activity.Since, m.snap.At)
	}
	if strings.TrimPrefix(word, "~") != t.Activity.State {
		src = t.Activity.State + ", " + src
	}
	return m.theme.Paint(tok, word) + " (" + src + ")"
}
