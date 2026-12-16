package tui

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
		"Tab / Shift-Tab  next / previous pane",
		"1 2 3            jump to pane",
		"Up Down j k      select",
		"Enter            open detail (narrow screens)",
		"[ ]              previous / next detail tab",
		"/                filter   Esc clears",
		"a                show / hide finished tickets",
		"x f              drop / fail selected (asks first)",
		"g c              graph / config view",
		"r                refresh now",
		"?                this help   q quit",
		"",
		"Colors:",
		"  " + m.theme.Paint("RUN", "RUN") + " running / ok    " + m.theme.Paint("WAIT", "WAIT") + " queued / warn",
		"  " + m.theme.Paint("HOLD", "HOLD") + " blocked / hold  " + m.theme.Paint("FAIL", "FAIL") + " failed / alarm",
		"  " + m.theme.Paint("DONE", "DONE") + " closed / done   " + m.theme.Paint("STALE", "STALE") + " stale / muted",
		"  " + m.theme.Paint("DROP", "DROP") + " dropped",
		"Activity: busy idle input unknown; ~ marks a guess from pane text",
	}
	w := 0
	for _, l := range lines {
		w = max(w, strWidth(l))
	}
	return m.theme.box(min(w+4, max(m.w-2, 10)), len(lines)+2, "Keys", prefix(lines), true)
}
