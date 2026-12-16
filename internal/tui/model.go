package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
)

func New(src Source, act Actions, theme Theme) *Model {
	f := textinput.New()
	f.Prompt = "/ "
	return &Model{src: src, act: act, theme: theme, now: time.Now, w: 100, h: 30, filter: f,
		loaded: map[string]Detail{}, loadErr: map[string]string{}, Interval: 2 * time.Second,
		vp: viewport.New(viewport.WithWidth(40), viewport.WithHeight(10))}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.refresh(), m.tick())
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
		m.syncViewport()
		return m, nil
	case tickMsg:
		m.clock = time.Time(msg)
		return m, tea.Batch(m.refresh(), m.tick())
	case SnapshotMsg:
		m.clock = m.now()
		if msg.Err != nil {
			m.refreshErr = msg.Err
			return m, nil
		}
		m.refreshErr = nil
		m.snap, m.have, m.agentsOK = cleanSnapshot(msg.Snap), true, false
		m.normalizeSelection()
		if t, ok := m.selected(); ok && m.tab > 0 {
			return m, m.loadDetail(t.ID)
		}
		return m, nil
	case DetailMsg:
		if msg.Err != nil {
			m.loadErr[msg.ID] = clean(msg.Err.Error(), false)
		} else {
			delete(m.loadErr, msg.ID)
			m.loaded[msg.ID] = cleanDetail(msg.D)
		}
		m.syncViewport()
		return m, nil
	case ActionMsg:
		if msg.Err != nil {
			m.notice = "action failed: " + clean(msg.Err.Error(), false)
		} else {
			m.notice = "done"
		}
		return m, m.refresh()
	case tea.KeyPressMsg:
		return m.key(msg)
	}
	return m, nil
}

var detailTabs = []string{"Status", "Output", "Deps", "Log"}

func (m *Model) tick() tea.Cmd {
	if m.Interval <= 0 {
		return nil
	}
	return tea.Tick(m.Interval, func(t time.Time) tea.Msg { return tickMsg(t) })
}

func (m *Model) refresh() tea.Cmd {
	src := m.src
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		s, err := src.Snapshot(ctx)
		return SnapshotMsg{Snap: s, Err: err}
	}
}

func (m *Model) loadDetail(id string) tea.Cmd {
	if id == "" {
		return nil
	}
	src := m.src
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		d, err := src.Detail(ctx, id)
		return DetailMsg{ID: id, D: d, Err: err}
	}
}

func (m *Model) list(p pane) []row {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if p == paneAgents {
		if !m.agentsOK || m.agentsFor != q {
			m.agents = agentRows(m.snap.Tickets, m.snap.Sessions, q, m.theme.glyphs(), m.showAll || q != "")
			m.agentsFor, m.agentsOK = q, true
		}
		return m.agents
	}
	var out []row
	for _, t := range m.snap.Tickets {
		if queuedState(t.State) && matches(t, q) {
			out = append(out, row{Ticket: t, match: true})
		}
	}
	return out
}

func (m *Model) index(p pane) int {
	first, firstMatch := -1, -1
	for i, r := range m.list(p) {
		if r.session {
			continue
		}
		if r.ID == m.sel[p] {
			return i
		}
		if first < 0 {
			first = i
		}
		if firstMatch < 0 && r.match {
			firstMatch = i
		}
	}
	if firstMatch >= 0 {
		return firstMatch
	}
	return first
}

func (m *Model) selected() (Ticket, bool) {
	panes := []pane{m.focus}
	if m.focus == paneHealth {
		panes = []pane{paneAgents, paneQueue}
	}
	for _, p := range panes {
		if i := m.index(p); i >= 0 {
			return m.list(p)[i].Ticket, true
		}
	}
	return Ticket{}, false
}

func (m *Model) normalizeSelection() {
	for _, p := range []pane{paneAgents, paneQueue} {
		id := ""
		if i := m.index(p); i >= 0 {
			id = m.list(p)[i].ID
		}
		m.sel[p] = id
	}
}

func (m *Model) move(delta int) {
	var seq []row
	var owner []pane
	for _, p := range []pane{paneAgents, paneQueue} {
		for _, r := range m.list(p) {
			if r.session {
				continue
			}
			seq = append(seq, r)
			owner = append(owner, p)
		}
	}
	if len(seq) == 0 {
		return
	}
	cur := -1
	if m.focus != paneHealth {
		if at := m.index(m.focus); at >= 0 {
			id := m.list(m.focus)[at].ID
			for i := range seq {
				if seq[i].ID == id && owner[i] == m.focus {
					cur = i
				}
			}
		}
	}
	next := cur + delta
	if cur < 0 && delta < 0 {
		next = len(seq) - 1
	}
	next = min(max(next, 0), len(seq)-1)
	m.focus = owner[next]
	m.sel[owner[next]] = seq[next].ID
}

func (m *Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if m.modal != nil {
		return m.modalKey(msg, k)
	}
	if m.filtering {
		switch k {
		case "enter":
			m.filtering = false
			m.filter.Blur()
		case "esc":
			m.filtering = false
			m.filter.Blur()
			m.filter.SetValue("")
		case "up", "down":
			if k == "up" {
				m.move(-1)
			} else {
				m.move(1)
			}
			m.syncViewport()
			return m, m.loadSelected()
		default:
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(msg)
			m.normalizeSelection()
			return m, cmd
		}
		m.normalizeSelection()
		return m, nil
	}
	m.notice = ""
	switch k {
	case "q", "ctrl+c":
		return m, tea.Quit
	case "?":
		m.help = !m.help
	case "esc":
		switch {
		case m.help:
			m.help = false
		case m.view != "":
			m.view = ""
		case m.detail:
			m.detail = false
		case m.filter.Value() != "":
			m.filter.SetValue("")
			m.normalizeSelection()
		}
	case "g":
		if m.view == "graph" {
			m.view = ""
		} else {
			m.view = "graph"
		}
	case "c":
		if m.view == "config" {
			m.view = ""
		} else {
			m.view = "config"
		}
	case "tab":
		m.view = ""
		m.focus = (m.focus + 1) % 3
	case "shift+tab":
		m.view = ""
		m.focus = (m.focus + 2) % 3
	case "1", "2", "3":
		m.view = ""
		m.focus = pane(k[0] - '1')
	case "up", "k":
		m.move(-1)
	case "down", "j":
		m.move(1)
	case "enter":
		if m.w < 60 {
			m.detail = true
		}
		return m, m.loadSelected()
	case "[":
		m.tab = (m.tab + len(detailTabs) - 1) % len(detailTabs)
		return m, m.loadSelected()
	case "]":
		m.tab = (m.tab + 1) % len(detailTabs)
		return m, m.loadSelected()
	case "r":
		return m, m.refresh()
	case "/":
		m.filtering = true
		return m, m.filter.Focus()
	case "a":
		m.showAll, m.agentsOK = !m.showAll, false
		m.normalizeSelection()
		m.syncViewport()
		return m, m.loadSelected()
	case "x", "f":
		m.openModal(k)
	}
	m.syncViewport()
	if k == "up" || k == "down" || k == "j" || k == "k" || k == "tab" || k == "shift+tab" || k == "1" || k == "2" || k == "3" {
		return m, m.loadSelected()
	}
	return m, nil
}

func (m *Model) loadSelected() tea.Cmd {
	if m.tab == 0 || m.tab == 2 {
		return nil
	}
	if t, ok := m.selected(); ok {
		return m.loadDetail(t.ID)
	}
	return nil
}

func (m *Model) openModal(k string) {
	t, ok := m.selected()
	if !ok || m.act == nil {
		return
	}
	switch t.State {
	case "closed", "failed", "dropped":
		m.notice = t.ID + " is already " + t.State
		return
	}
	disp, verb := "dropped", "Drop"
	if k == "f" {
		disp, verb = "failed", "Fail"
	}
	in := textinput.New()
	in.Prompt = "Reason: "
	in.Focus()
	m.modal = &modal{req: CloseRequest{ID: t.ID, Attempt: t.Attempt, Disposition: disp}, verb: verb, name: t.Name, reason: in}
}

func (m *Model) modalKey(msg tea.KeyPressMsg, k string) (tea.Model, tea.Cmd) {
	switch k {
	case "esc", "ctrl+c":
		m.modal = nil
		m.notice = "cancelled"
		return m, nil
	case "enter":
		reason := strings.TrimSpace(m.modal.reason.Value())
		if reason == "" {
			m.modal.problem = "a reason is required"
			return m, nil
		}
		req := m.modal.req
		req.Reason = reason
		m.modal = nil
		act := m.act
		return m, func() tea.Msg {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			return ActionMsg{Err: act.Close(ctx, req)}
		}
	}
	var cmd tea.Cmd
	m.modal.reason, cmd = m.modal.reason.Update(msg)
	m.modal.problem = ""
	return m, cmd
}

func (m *Model) syncViewport() {
	f := Layout(m.w, m.h, m.detail)
	w, h := f.Detail.W-2, f.Detail.H-4
	if w < 1 || h < 1 {
		return
	}
	m.vp.SetWidth(w)
	m.vp.SetHeight(h)
	if t, ok := m.selected(); ok {
		m.vp.SetContent(m.tabText(t))
	}
}

func (m *Model) age() string {
	if !m.have {
		return "loading"
	}
	d := m.clock.Sub(m.snap.At).Round(time.Second)
	if d < 0 {
		d = 0
	}
	return fmt.Sprintf("%s ago", d)
}
