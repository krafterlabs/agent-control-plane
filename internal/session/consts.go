package session

import "errors"

const PID_LOCATOR_PREFIX = "pid:"

var ErrNotPermitted = errors.New("session: not permitted")

var ErrUnknownCaller = errors.New("session: caller is not an enrolled session (run `acp role worker|orchestrator`)")

var ErrNotEnrolled = errors.New("session: not enrolled")

var interpreters = map[string]bool{"node": true, "bun": true, "deno": true, "npx": true}
