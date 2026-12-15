package provider

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"acp/internal/constants"
	"acp/internal/provider/claude"
)

func PaneHint(adapter, text string) string {
	switch adapter {
	case "claude":
		return claude.PaneHint(cleanPane(text))
	}
	return ""
}

func HasPaneHint(adapter string) bool { return adapter == "claude" }

func cleanPane(s string) string {
	s = ansiSeq.ReplaceAllString(s, "")
	s = strings.Map(func(r rune) rune {
		if r == '\n' {
			return r
		}
		if r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, s)
	if len(s) > constants.ACTIVITY_PANE_MAX_BYTES {
		s = s[len(s)-constants.ACTIVITY_PANE_MAX_BYTES:]
		for len(s) > 0 && !utf8.RuneStart(s[0]) {
			s = s[1:]
		}
	}
	return s
}
