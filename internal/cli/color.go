package cli

import (
	"io"
	"os"

	"golang.org/x/term"

	"acp/internal/tui"
)

func (i IO) theme() tui.Theme {
	th := tui.ThemeFromEnv(i.Getenv, false)
	th.NoColor = th.NoColor || !isTerminal(i.Out) || i.Getenv("TERM") == "dumb" || i.Getenv("TERM") == "linux"
	return th
}

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

func stateWord(th tui.Theme, state string, width int) string {
	word, tok := tui.Label(state)
	return th.Paint(tok, padRight(word, width))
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
