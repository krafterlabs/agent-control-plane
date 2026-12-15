package tui

import (
	"strings"

	tea "charm.land/bubbletea/v2"
)

func (m *Model) View() tea.View {
	v := tea.NewView(m.Render())
	v.AltScreen = true
	return v
}

func (m *Model) Render() string {
	w, h := max(m.w, 1), max(m.h, 1)
	f := Layout(w, h, m.detail)
	var body []string
	switch {
	case f.Mode == ModeTiny:
		body = m.tinyBody(w, f.BodyH)
	case m.view != "":
		body = m.altView(w, f.BodyH)
	case f.Mode == ModeNarrow:
		if m.detail {
			body = m.theme.box(w, f.BodyH, m.detailTitle(), m.detailLines(w-2, f.BodyH-2), true)
		} else {
			body = m.paneBox(m.focus, w, f.BodyH)
		}
	default:
		m.growHealth(&f)
		left := m.paneBox(paneAgents, f.Agents.W, f.Agents.H)
		if f.Queue.H > 0 {
			left = append(left, m.paneBox(paneQueue, f.Queue.W, f.Queue.H)...)
		}
		left = append(left, m.paneBox(paneHealth, f.Health.W, f.Health.H)...)
		right := m.theme.box(f.Detail.W, f.Detail.H, m.detailTitle(), m.detailLines(f.Detail.W-2, f.Detail.H-2), false)
		body = joinH(left, right, f.Agents.W, f.Detail.W)
	}
	for len(body) < f.BodyH {
		body = append(body, "")
	}
	body = body[:f.BodyH]
	switch {
	case m.modal != nil:
		body = overlay(body, m.modalBox(), w)
	case m.help:
		body = overlay(body, m.helpBox(), w)
	}
	lines := make([]string, 0, h)
	for _, l := range body {
		lines = append(lines, fit(l, w, ""))
	}
	lines = append(lines, m.footer(w))
	return strings.Join(lines, "\n")
}

var paneTitles = [3]string{"[1] Agents", "[2] Queue", "[3] Health"}

func (m *Model) tinyBody(w, h int) []string {
	out := []string{" " + m.versionLabel()}
	if !m.have {
		out = append(out, " loading...")
	} else if t, ok := m.selected(); ok {
		word, tok := Label(t.State)
		out = append(out, " > "+m.theme.Paint(tok, word)+" "+t.ID+" "+t.Name)
		if h > 2 && t.Reason != "" {
			out = append(out, " "+t.Reason)
		}
	} else {
		out = append(out, " no tickets")
	}
	if m.refreshErr != nil && h > 2 {
		out = append(out, " "+m.theme.Paint("STALE", "STALE")+" refresh failed")
	}
	return out
}

func (m *Model) dot() string {
	if m.theme.ASCII {
		return "-"
	}
	return "·"
}

func (m *Model) growHealth(f *Frame) {
	need := len(m.healthLines(f.Health.W-2, 1<<30)) - (f.Health.H - 2)
	for _, h := range []*int{&f.Queue.H, &f.Agents.H} {
		if need <= 0 || *h == 0 {
			continue
		}
		take := min(need, max(*h-4, 0))
		*h -= take
		f.Health.H += take
		need -= take
	}
}
