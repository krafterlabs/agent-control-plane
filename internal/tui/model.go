package tui

import (
	"context"
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
)

func New(src Source, act Actions, theme Theme) *Model {
	f := textinput.New()
	f.Prompt = "/ "
	return &Model{src: src, act: act, theme: theme, now: time.Now, w: 100, h: 30, filter: f, bucket: BUCKET_ACTIVE,
		loaded: map[string]Detail{}, loadErr: map[string]string{}, Interval: 2 * time.Second}
}

func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.refresh(), m.tick())
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.w, m.h = msg.Width, msg.Height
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
		m.snap, m.have, m.rowsOK, m.graph, m.gm = cleanSnapshot(msg.Snap), true, false, nil, nil
		m.normalizeSelection()
		return m, m.loadSelected()
	case DetailMsg:
		if msg.Err != nil {
			m.loadErr[msg.ID] = clean(msg.Err.Error(), false)
		} else {
			delete(m.loadErr, msg.ID)
			m.loaded[msg.ID] = cleanDetail(msg.D)
		}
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

func (m *Model) list() []row {
	q := strings.ToLower(strings.TrimSpace(m.filter.Value()))
	if !m.rowsOK || m.rowsFor != q {
		m.rows = agentRows(m.snap, q, m.theme.glyphs(), m.bucket)
		m.rowsFor, m.rowsOK = q, true
	}
	return m.rows
}

func (m *Model) index() int {
	first, firstMatch, firstTicket := -1, -1, -1
	for i, r := range m.list() {
		if r.note != "" {
			continue
		}
		if r.key == m.sel {
			return i
		}
		if first < 0 {
			first = i
		}
		if firstMatch < 0 && r.match {
			firstMatch = i
		}
		if firstTicket < 0 && r.match && !r.session {
			firstTicket = i
		}
	}
	switch {
	case firstTicket >= 0:
		return firstTicket
	case firstMatch >= 0:
		return firstMatch
	}
	return first
}

func (m *Model) selected() (row, bool) {
	if m.view == VIEW_GRAPH {
		return m.graphRow()
	}
	if i := m.index(); i >= 0 {
		return m.list()[i], true
	}
	return row{}, false
}

func (m *Model) normalizeSelection() {
	if m.view == VIEW_GRAPH {
		return
	}
	if r, ok := m.selected(); ok {
		m.sel = r.key
	} else {
		m.sel = ""
	}
}

func (m *Model) move(delta int) {
	l := m.list()
	i := m.index()
	if i < 0 {
		return
	}
	for j := i + delta; j >= 0 && j < len(l); j += delta {
		if l[j].note == "" {
			m.sel, m.scroll = l[j].key, 0
			return
		}
	}
}

func (m *Model) setBucket(step int) {
	at := 0
	for i, b := range BUCKETS {
		if b.key == m.bucket {
			at = i
		}
	}
	m.bucket = BUCKETS[(at+step+len(BUCKETS))%len(BUCKETS)].key
	m.rowsOK, m.sel, m.scroll = false, "", 0
	m.normalizeSelection()
}

func (m *Model) show(view string) {
	if view == VIEW_GRAPH && m.view == VIEW_AGENTS {
		if r, ok := m.selected(); ok {
			if g, _ := m.graphFix(); g != nil {
				for _, root := range g.roots {
					if root.find(r.key) != nil {
						m.gsel = r.key
					}
				}
			}
		}
	}
	m.view, m.scroll, m.gscroll, m.hscroll, m.detail = view, 0, 0, 0, false
	m.gfollow = view == VIEW_GRAPH
}

func (m *Model) key(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	k := msg.String()
	if m.modal != nil {
		return m.modalKey(msg, k)
	}
	if m.picker != nil {
		return m.pickerKey(k)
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
			step := 1
			if k == "up" {
				step = -1
			}
			if m.view == VIEW_GRAPH {
				m.graphMove(step)
			} else {
				m.move(step)
			}
			return m, m.loadSelected()
		default:
			var cmd tea.Cmd
			m.filter, cmd = m.filter.Update(msg)
			m.normalizeSelection()
			m.graphSearch()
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
		case m.view == VIEW_GRAPH && m.detail:
			m.detail, m.scroll = false, 0
		case m.view == VIEW_GRAPH && m.filter.Value() != "":
			m.filter.SetValue("")
			m.graphChanged()
		case m.view != VIEW_AGENTS:
			m.show(VIEW_AGENTS)
		case m.detail:
			m.detail, m.scroll = false, 0
		case m.filter.Value() != "":
			m.filter.SetValue("")
			m.normalizeSelection()
		}
	case "1", "2", "3", "4":
		m.show(VIEWS[k[0]-'1'].key)
	case "g", "c":
		to := VIEW_GRAPH
		if k == "c" {
			to = VIEW_CONFIG
		}
		if m.view == to {
			to = VIEW_AGENTS
		}
		m.show(to)
	case "tab", "shift+tab":
		step := 1
		if k == "shift+tab" {
			step = len(VIEWS) - 1
		}
		for i, v := range VIEWS {
			if v.key == m.view {
				m.show(VIEWS[(i+step)%len(VIEWS)].key)
				break
			}
		}
	case "pgdown", "pgup":
		step := max((m.h-6)/2, 1)
		if k == "pgup" {
			step = -step
		}
		if m.view == VIEW_GRAPH && !m.detail {
			m.gscroll = max(m.gscroll+step, 0)
		} else {
			m.scroll = max(m.scroll+step, 0)
		}
		m.Render()
	case "up", "k", "down", "j":
		step := 1
		if k == "up" || k == "k" {
			step = -1
		}
		if m.view == VIEW_GRAPH {
			m.graphMove(step)
			return m, m.loadSelected()
		}
		if m.view != VIEW_AGENTS {
			m.scroll = max(m.scroll+step, 0)
			m.Render()
			return m, nil
		}
		m.move(step)
		return m, m.loadSelected()
	case "left", "h", "right", "l":
		step := 1
		if k == "left" || k == "h" {
			step = -1
		}
		switch m.view {
		case VIEW_AGENTS:
			m.setBucket(step)
			return m, m.loadSelected()
		case VIEW_GRAPH:
			m.hscroll = max(m.hscroll+step*GRAPH_PAN, 0)
			m.Render()
		}
	case "enter":
		if _, ok := m.selected(); ok && (m.view == VIEW_AGENTS || m.view == VIEW_GRAPH) {
			m.detail, m.scroll = true, 0
		}
		return m, m.loadSelected()
	case "[", "]":
		if m.view == VIEW_GRAPH && !m.detail {
			if k == "[" {
				m.graphSwitch(-1)
			} else {
				m.graphSwitch(1)
			}
			return m, nil
		}
		step := 1
		if k == "[" {
			step = len(detailTabs) - 1
		}
		m.tab, m.scroll = (m.tab+step)%len(detailTabs), 0
		return m, m.loadSelected()
	case "r":
		return m, m.refresh()
	case "/":
		if m.view != VIEW_GRAPH {
			m.show(VIEW_AGENTS)
		}
		m.filtering = true
		return m, m.filter.Focus()
	case "a":
		if m.bucket == BUCKET_ALL {
			m.bucket = BUCKET_ACTIVE
		} else {
			m.bucket = BUCKET_ALL
		}
		m.rowsOK = false
		m.normalizeSelection()
		return m, m.loadSelected()
	case "R":
		m.openPicker()
	case "x", "f":
		m.openModal(k)
	}
	return m, nil
}

func (m *Model) openPicker() {
	r, ok := m.selected()
	switch {
	case !ok || m.act == nil || m.view != VIEW_AGENTS:
	case Layout(m.w, m.h, m.detail).Mode == ModeTiny:
		m.notice = "window too small to choose a role; make it taller"
	case !r.session:
		m.notice = "a worker's role comes from its ticket: acp launch ROLE --text ..."
	case r.sess.State != "live" || r.sess.PID == 0:
		m.notice = "only an agent that is running outside ACP can be given a role here"
	default:
		s := r.sess
		m.picker = &s
	}
}

func (m *Model) pickerKey(k string) (tea.Model, tea.Cmd) {
	role, ok := map[string]string{"o": "orchestrator", "d": "driver", "n": ""}[k]
	if k == "esc" || k == "ctrl+c" {
		m.picker = nil
		m.notice = "cancelled"
	}
	if !ok {
		return m, nil
	}
	req := RoleRequest{PID: m.picker.PID, Birth: m.picker.Birth, Role: role}
	m.picker = nil
	act := m.act
	return m, func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return ActionMsg{Err: act.SetRole(ctx, req)}
	}
}

func (m *Model) loadSelected() tea.Cmd {
	if !m.detail || m.tab == 2 {
		return nil
	}
	if r, ok := m.selected(); ok && !r.session {
		if _, have := m.loaded[r.ID]; m.tab == 0 && have {
			return nil
		}
		return m.loadDetail(r.ID)
	}
	return nil
}

func (m *Model) openModal(k string) {
	r, ok := m.selected()
	if !ok || m.act == nil || m.view != VIEW_AGENTS {
		return
	}
	if r.session {
		m.notice = "x and f work on tickets; press R to change this agent's role"
		return
	}
	t := r.Ticket
	switch t.State {
	case "closed", "failed", "dropped":
		m.notice = t.Label() + " is already " + t.State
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
