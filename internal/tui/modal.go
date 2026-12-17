package tui

import "fmt"

func (m *Model) modalBox() []string {
	md := m.modal
	lines := []string{
		m.kv("Target", md.req.ID+" "+md.name),
		m.kv("Action", md.verb+" (disposition: "+md.req.Disposition+")"),
		md.reason.View(),
	}
	if md.problem != "" {
		lines = append(lines, m.theme.Paint("FAIL", "! "+md.problem))
	}
	lines = append(lines, "", "Enter confirm  Esc cancel")
	w := 0
	for _, l := range lines {
		w = max(w, strWidth(l))
	}
	return m.theme.box(min(w+4, max(m.w-2, 10)), len(lines)+2, "Confirm", prefix(lines), true)
}

func prefix(ls []string) []string {
	out := make([]string, len(ls))
	for i, l := range ls {
		out[i] = " " + l
	}
	return out
}

func (m *Model) helpBox() []string {
	lines := []string{
		"1 2 3 4   Agents, Graph, Setup, Config   (Tab cycles)",
		"Up Down   select an agent or ticket (on Graph: a box)",
		"Left Right  Active, Done, Dropped, Failed, All",
		"Enter     open details   Esc closes them",
		"[ ]       Status, Output, Deps, Log in the details;",
		"          on Graph: the previous or next orchestrator",
		"PgUp PgDn scroll details and long screens",
		"/         filter by name, app, role, folder or state;",
		"          on Graph it jumps to any agent in any orchestrator",
		"a         jump between Active and All",
		"R         give the selected agent a role, or remove it",
		"x f       drop / fail the selected ticket (asks first)",
		"r         refresh now   ?  this help   q  quit",
		"",
		"Colors:",
		"  " + m.theme.Paint("RUN", "RUN") + " running / ok    " + m.theme.Paint("WAIT", "WAIT") + " queued / warn",
		"  " + m.theme.Paint("HOLD", "HOLD") + " blocked / hold  " + m.theme.Paint("FAIL", "FAIL") + " failed / alarm",
		"  " + m.theme.Paint("DONE", "DONE") + " closed / done   " + m.theme.Paint("STALE", "STALE") + " stale / muted",
		"  " + m.theme.Paint("READY", "READY") + " reported: review and close it",
		"  " + m.theme.Paint("DROP", "DROP") + " dropped",
		"Activity: busy idle input unknown; ~ marks a guess from pane text",
	}
	w := 0
	for _, l := range lines {
		w = max(w, strWidth(l))
	}
	return m.theme.box(min(w+4, max(m.w-2, 10)), len(lines)+2, "Keys", prefix(lines), true)
}

func (m *Model) pickerBox() []string {
	s := *m.picker
	lines := []string{
		m.kv("Agent", sessionName(s)),
		m.kv("Folder", orDash(s.Dir)),
		m.kv("Process", fmt.Sprint(s.PID)),
		m.kv("Now", orDash(s.Role)),
		"",
		m.theme.Key("o") + "  orchestrator   plans work and launches other agents",
		m.theme.Key("d") + "  driver         does a task it is given and reports back",
		m.theme.Key("n") + "  no role        remove it from ACP",
		"",
		"Esc cancel",
	}
	w := 0
	for _, l := range lines {
		w = max(w, strWidth(l))
	}
	return m.theme.box(min(w+4, max(m.w-2, 10)), len(lines)+2, "Role for "+appName(s.App), prefix(lines), true)
}
