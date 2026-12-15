package tui

import (
	"strings"

	"charm.land/lipgloss/v2"

	"acp/internal/constants"
	"acp/internal/types"
)

func ThemeFromEnv(getenv func(string) string, ascii bool) Theme {
	t := Theme{Dark: getenv("ACP_THEME") != "light"}
	t.NoColor = getenv("NO_COLOR") != ""
	t.ASCII = ascii || getenv("ACP_ASCII") == "1" || getenv("TERM") == "linux"
	return t
}

func (t Theme) Paint(token, s string) string {
	if t.NoColor {
		return s
	}
	return t.style(token).Render(s)
}

func (t Theme) Muted(s string) string {
	if t.NoColor {
		return s
	}
	return t.style("STALE").Faint(true).Render(s)
}

func Label(state string) (word, token string) {
	if l, ok := stateLabels[state]; ok {
		return l.word, l.token
	}
	return "STALE", "STALE"
}

func ActivityLabel(a types.Activity) (word, token string) {
	if a.State == "" {
		return "", ""
	}
	l, ok := activityLabels[a.State]
	if !ok {
		l = activityLabels[constants.ACTIVITY_UNKNOWN]
	}
	if a.Heuristic {
		return "~" + l.word, l.token
	}
	return l.word, l.token
}

func Severity(percent, ceiling int) string {
	if ceiling <= 0 {
		if percent >= 70 {
			return "WAIT"
		}
		return "RUN"
	}
	switch {
	case percent >= ceiling:
		return "FAIL"
	case percent >= ceiling*7/10:
		return "WAIT"
	}
	return "RUN"
}

func (t Theme) Key(s string) string {
	if t.NoColor {
		return s
	}
	return t.style("FOCUS").Bold(true).Render(s)
}

var stateLabels = map[string]struct{ word, token string }{
	"running":   {"RUN", "RUN"},
	"closed":    {"DONE", "DONE"},
	"queued":    {"WAIT", "WAIT"},
	"reserved":  {"WAIT", "WAIT"},
	"reported":  {"WAIT", "WAIT"},
	"blocked":   {"HOLD", "HOLD"},
	"uncertain": {"HOLD", "HOLD"},
	"failed":    {"FAIL", "FAIL"},
}

var activityLabels = map[string]struct{ word, token string }{
	constants.ACTIVITY_WORKING:       {"busy", "RUN"},
	constants.ACTIVITY_IDLE:          {"idle", "WAIT"},
	constants.ACTIVITY_WAITING_INPUT: {"input", "HOLD"},
	constants.ACTIVITY_UNKNOWN:       {"unknown", "STALE"},
}

var palette = map[string]pair{
	"RUN":   {"#86EFAC", "#166534"},
	"DONE":  {"#5EEAD4", "#115E59"},
	"WAIT":  {"#FDE68A", "#854D0E"},
	"HOLD":  {"#FDBA74", "#9A3412"},
	"FAIL":  {"#FDA4AF", "#9F1239"},
	"STALE": {"#CBD5E1", "#475569"},
	"FOCUS": {"#93C5FD", "#1D4ED8"},
}

func (t Theme) style(token string) lipgloss.Style {
	if t.NoColor {
		return lipgloss.NewStyle()
	}
	p := palette[token]
	c := p.light
	if t.Dark {
		c = p.dark
	}
	return lipgloss.NewStyle().Foreground(lipgloss.Color(c))
}

func (t Theme) glyphs() glyphs {
	if t.ASCII {
		return glyphs{"-", "|", "+", "+", "+", "+", ">", "..."}
	}
	return glyphs{"─", "│", "┌", "┐", "└", "┘", ">", "…"}
}

func pad(s string, w int) string {
	if n := w - strWidth(s); n > 0 {
		return s + strings.Repeat(" ", n)
	}
	return s
}

func stageMeter(state string) string {
	n := 0
	switch state {
	case "reserved":
		n = 1
	case "running", "blocked", "uncertain":
		n = 2
	case "reported":
		n = 4
	case "closed", "failed", "dropped":
		n = 5
	}
	return "[" + strings.Repeat("#", n) + strings.Repeat("-", 5-n) + "]"
}
