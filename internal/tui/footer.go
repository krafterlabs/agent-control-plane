package tui

import "strings"

func (m *Model) tabBar() string {
	var parts []string
	for i, n := range detailTabs {
		if i == m.tab {
			parts = append(parts, m.theme.Paint("FOCUS", "["+n+"]"))
		} else {
			parts = append(parts, n)
		}
	}
	return " " + strings.Join(parts, " ")
}

func (m *Model) hintItems() (head, tail []string) {
	switch {
	case m.filtering:
		return []string{"type to filter", "Enter keep", "Esc clear"}, nil
	case m.modal != nil:
		return []string{"Enter confirm", "Esc cancel"}, nil
	case m.picker != nil:
		return []string{"o orchestrator", "d driver", "n no role", "Esc cancel"}, nil
	case m.help:
		return nil, []string{"? close"}
	}
	tail = []string{"? help", "q quit"}
	ud := "↑↓ select"
	if m.theme.ASCII {
		ud = "Up/Down select"
	}
	switch {
	case m.view == VIEW_GRAPH:
		pan := "←→↑↓ scroll"
		if m.theme.ASCII {
			pan = "arrows scroll"
		}
		return []string{"Esc back", pan}, tail
	case m.view != VIEW_AGENTS:
		return []string{"Esc back", "PgDn scroll"}, tail
	case m.detail:
		return []string{"Esc close", "[ ] tab", "PgDn scroll", ud}, tail
	}
	head = []string{"Enter details", "/ filter", ud}
	if r, ok := m.selected(); ok && r.session {
		head = append(head, "R role")
	} else if ok && !terminalState(r.State) {
		head = append(head, "x drop", "f fail")
	}
	return append(head, "r refresh"), tail
}

func (m *Model) hints(avail int) string {
	head, tail := m.hintItems()
	for {
		parts := append(append([]string(nil), head...), tail...)
		if strWidth(strings.Join(parts, "  ")) <= avail || len(head) == 0 {
			for i, p := range parts {
				parts[i] = m.colorHint(p)
			}
			return strings.Join(parts, "  ")
		}
		head = head[:len(head)-1]
	}
}

func (m *Model) colorHint(item string) string {
	key, desc, found := strings.Cut(item, " ")
	if strings.HasPrefix(item, "[ ]") {
		key, desc, found = "[ ]", strings.TrimPrefix(item, "[ ] "), true
	}
	if !found || item == "type to filter" {
		return item
	}
	return m.theme.Key(key) + " " + m.theme.Muted(desc)
}

func (m *Model) footer(w int) string {
	right := ""
	switch {
	case m.notice != "":
		right = m.theme.Paint("FAIL", "!") + " " + m.notice
		if m.notice == "done" || m.notice == "cancelled" {
			right = m.notice
		}
	case m.filtering:
		right = m.filter.View()
	case m.refreshErr != nil:
		right = m.theme.Paint("STALE", "STALE") + " refresh failed " + m.age()
	case m.have:
		right = m.snap.Host + " " + m.dot() + " " + m.age()
	}
	left := " " + m.hints(w-strWidth(right)-4)
	gap := max(w-strWidth(left)-strWidth(right)-1, 1)
	return fit(left+strings.Repeat(" ", gap)+right, w, m.theme.glyphs().ell)
}

func (m *Model) versionLabel() string {
	v := strings.TrimPrefix(m.snap.Version, "v")
	if v == "" || v == "dev" {
		return "acp dev"
	}
	return "acp v" + v
}
