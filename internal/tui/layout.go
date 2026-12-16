package tui

func Layout(w, h int, detail bool) Frame {
	w = max(w, 1)
	body := max(h-3, 1)
	f := Frame{BodyH: body}
	switch {
	case h < 12:
		f.Mode, f.BodyH = ModeTiny, max(h-1, 1)
		return f
	case w < 60:
		f.Mode = ModeNarrow
	case w < 100:
		f.Mode = ModeMedium
	}
	switch {
	case !detail:
		f.List = Rect{w, body}
	case w < DETAIL_SPLIT_MIN_WIDTH:
		f.Detail = Rect{w, body}
	default:
		f.List = Rect{w * 58 / 100, body}
		f.Detail = Rect{w - f.List.W, body}
	}
	return f
}
