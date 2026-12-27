package constants

import "errors"

var (
	ERR_PROC_GONE      = errors.New("proc: process gone")
	ERR_PROC_MALFORMED = errors.New("proc: malformed process record")
)

const PROC_DARWIN_ZOMBIE = 5
