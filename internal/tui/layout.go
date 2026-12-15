package tui

func Layout(w, h int, showDetailNarrow bool) Frame {
	if w < 1 {
		w = 1
	}
	body := h - 1
	if body < 1 {
		body = 1
	}
	f := Frame{BodyH: body}
	switch {
	case h < 12:
		f.Mode = ModeTiny
		return f
	case w < 60:
		f.Mode = ModeNarrow
		if showDetailNarrow {
			f.Detail = Rect{w, body}
		} else {
			f.Agents = Rect{w, body}
			f.Queue = Rect{w, body}
			f.Health = Rect{w, body}
		}
		return f
	}
	left := w * 36 / 100
	if w >= 100 {
		if left < 34 {
			left = 34
		}
	} else {
		f.Mode = ModeMedium
		if left < 28 {
			left = 28
		}
	}
	health := 5
	if body < 20 {
		health = 4
	}
	rest := body - health
	agents := rest * 6 / 10
	queue := rest - agents
	if agents < 3 {
		agents, queue = rest, 0
	}
	f.Agents = Rect{left, agents}
	f.Queue = Rect{left, queue}
	f.Health = Rect{left, health}
	f.Detail = Rect{w - left, body}
	return f
}
