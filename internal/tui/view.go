package tui

import (
	"fmt"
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
	if f.Mode == ModeTiny {
		return m.frame(m.tinyBody(w, f.BodyH), f.BodyH, w, nil)
	}
	left := m.listBox
	if m.view == VIEW_GRAPH {
		left = m.altView
	}
	var body []string
	switch {
	case m.view != VIEW_AGENTS && m.view != VIEW_GRAPH:
		body = m.altView(w, f.BodyH)
	case f.List.W == 0:
		body = m.theme.box(w, f.BodyH, m.detailTitle(), m.detailLines(w-2, f.BodyH-2), true)
	case f.Detail.W == 0:
		body = left(w, f.BodyH)
	default:
		right := m.theme.box(f.Detail.W, f.Detail.H, m.detailTitle(), m.detailLines(f.Detail.W-2, f.Detail.H-2), true)
		body = joinH(left(f.List.W, f.List.H), right, f.List.W, f.Detail.W)
	}
	return m.frame(body, f.BodyH, w, []string{m.viewBar(w), m.statusLine(w)})
}

func (m *Model) frame(body []string, bodyH, w int, chrome []string) string {
	for len(body) < bodyH {
		body = append(body, "")
	}
	body = body[:bodyH]
	switch {
	case m.modal != nil:
		body = overlay(body, m.modalBox(), w)
	case m.picker != nil:
		body = overlay(body, m.pickerBox(), w)
	case m.help:
		body = overlay(body, m.helpBox(), w)
	}
	var all []string
	if len(chrome) == 2 {
		all = append(append([]string{chrome[0]}, body...), chrome[1])
	} else {
		all = body
	}
	lines := make([]string, 0, len(all)+1)
	for _, l := range all {
		lines = append(lines, fit(l, w, ""))
	}
	lines = append(lines, m.footer(w))
	return strings.Join(lines, "\n")
}

func (m *Model) viewBar(w int) string {
	var parts []string
	for i, v := range VIEWS {
		s := fmt.Sprintf("%d %s", i+1, v.title)
		if v.key == m.view {
			s = m.theme.Paint("FOCUS", "["+s+"]")
		} else {
			s = " " + s + " "
		}
		parts = append(parts, s)
	}
	left := " " + strings.Join(parts, " ")
	right := m.versionLabel()
	if gap := w - strWidth(left) - strWidth(right) - 1; gap > 0 {
		left += strings.Repeat(" ", gap) + right
	}
	return fit(left, w, m.theme.glyphs().ell)
}

func (m *Model) tinyBody(w, h int) []string {
	out := []string{" " + m.versionLabel()}
	if !m.have {
		out = append(out, " loading...")
	} else if r, ok := m.selected(); ok {
		word, tok := Label(r.State)
		out = append(out, " > "+m.theme.Paint(tok, word)+" "+r.ID+" "+r.Name)
		if h > 2 && r.Reason != "" {
			out = append(out, " "+r.Reason)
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
