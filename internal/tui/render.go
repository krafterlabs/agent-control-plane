package tui

import (
	"strings"

	"github.com/charmbracelet/x/ansi"
)

func strWidth(s string) int { return ansi.StringWidth(s) }

func fit(s string, w int, ell string) string {
	if w <= 0 {
		return ""
	}
	if strWidth(s) > w {
		s = ansi.Truncate(s, w, ell)
	}
	return pad(s, w)
}

func (t Theme) box(w, h int, title string, lines []string, focused bool) []string {
	if h < 2 || w < 4 {
		return nil
	}
	g := t.glyphs()
	bt := "FOCUS"
	paintB := func(s string) string {
		if focused {
			return t.Paint(bt, s)
		}
		return t.Muted(s)
	}
	inner := w - 2
	ttl := " " + title + " "
	if strWidth(ttl) > inner-2 {
		ttl = ansi.Truncate(ttl, inner-2, g.ell)
	}
	titleStyled := ttl
	if focused {
		titleStyled = t.Paint(bt, ttl)
	}
	topLine := paintB(g.tl+g.h) + titleStyled + paintB(strings.Repeat(g.h, max(0, inner-1-strWidth(ttl)))+g.tr)
	out := []string{topLine}
	for i := 0; i < h-2; i++ {
		l := ""
		if i < len(lines) {
			l = lines[i]
		}
		out = append(out, paintB(g.v)+fit(l, inner, g.ell)+paintB(g.v))
	}
	out = append(out, paintB(g.bl+strings.Repeat(g.h, inner)+g.br))
	return out
}

func joinH(left, right []string, lw, rw int) []string {
	n := max(len(left), len(right))
	out := make([]string, n)
	for i := range out {
		l, r := strings.Repeat(" ", lw), strings.Repeat(" ", rw)
		if i < len(left) {
			l = left[i]
		}
		if i < len(right) {
			r = right[i]
		}
		out[i] = l + r
	}
	return out
}

func overlay(body []string, block []string, w int) []string {
	if len(block) == 0 || len(body) == 0 {
		return body
	}
	out := append([]string(nil), body...)
	top := max(0, (len(out)-len(block))/2)
	for i, bl := range block {
		if top+i >= len(out) {
			break
		}
		left := max(0, (w-strWidth(bl))/2)
		out[top+i] = fit(strings.Repeat(" ", left)+bl, w, "")
	}
	return out
}
