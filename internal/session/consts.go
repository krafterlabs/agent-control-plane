package session

import (
	"errors"
	"fmt"
)

const PID_LOCATOR_PREFIX = "pid:"

var ErrNotPermitted = errors.New("session: not permitted")

var ERR_MANAGED_WRITE = fmt.Errorf("%w: a managed worker cannot change ACP config, roles, installation or dashboard", ErrNotPermitted)

var ERR_OPERATOR_TERMINAL = fmt.Errorf("%w: --operator needs your own interactive terminal", ErrNotPermitted)

var ErrUnknownCaller = errors.New("session: caller is not an enrolled session (run `acp role worker|orchestrator`)")

var ErrNotEnrolled = errors.New("session: not enrolled")

var interpreters = map[string]bool{"node": true, "bun": true, "deno": true, "npx": true}
