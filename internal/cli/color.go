package cli

import (
	"io"
	"os"

	"golang.org/x/term"

	"acp/internal/constants"
	"acp/internal/types"
	"acp/internal/utils"
)

func (i IO) theme() types.Theme {
	kind := i.Getenv("TERM")
	return types.Theme{
		Dark:    i.Getenv(constants.ENV_ACP_THEME) != "light",
		NoColor: i.Getenv("NO_COLOR") != "" || !isTerminal(i.Out) || kind == "dumb" || kind == "linux",
	}
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func paint(th types.Theme, token, s string) string {
	if th.NoColor {
		return s
	}
	c := constants.STATE_COLORS[token].Light
	if th.Dark {
		c = constants.STATE_COLORS[token].Dark
	}
	return "\x1b[38;2;" + c + "m" + s + "\x1b[m"
}

func stateWord(th types.Theme, state string, width int) string {
	l, ok := constants.STATE_LABELS[state]
	if !ok {
		l = constants.STATE_LABELS["stale"]
	}
	return paint(th, l.Token, padRight(l.Word, width))
}

func severity(percent, ceiling int) string {
	warn := 70
	if ceiling > 0 {
		if percent >= ceiling {
			return constants.COLOR_FAIL
		}
		warn = utils.WarnAt(ceiling)
	}
	if percent >= warn {
		return constants.COLOR_WAIT
	}
	return constants.COLOR_RUN
}

func padRight(s string, w int) string {
	for len(s) < w {
		s += " "
	}
	return s
}

func isInputTerminal(r io.Reader) bool {
	f, ok := r.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}
