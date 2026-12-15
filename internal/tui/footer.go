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
	case m.help:
		return nil, []string{"? close"}
	}
	sel := "↑↓ select"
	if m.theme.ASCII {
		sel = "Up/Down select"
	}
	head = []string{"Tab pane", sel, "[ ] tab", "r refresh", "/ filter"}
	if m.focus != paneHealth {
		head = []string{"Tab pane", sel, "x drop", "f fail", "[ ] tab", "r refresh", "/ filter"}
	}
	return head, []string{"? help", "q quit"}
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
		ver := m.versionLabel()
		for _, r := range []string{ver + " " + m.dot() + " " + m.snap.Host + " " + m.dot() + " " + m.age(), ver + " " + m.dot() + " " + m.age()} {
			right = r
			if strWidth(r)+17 <= w {
				break
			}
		}
		if strWidth(right)+17 > w {
			right = ver
		}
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
