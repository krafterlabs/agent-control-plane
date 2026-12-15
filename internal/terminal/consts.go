package terminal

import "errors"

var ErrGone = errors.New("terminal: target gone")

var ErrUncertain = errors.New("terminal: launch outcome uncertain")

var ErrIdentity = errors.New("terminal: identity mismatch (locator reused)")
