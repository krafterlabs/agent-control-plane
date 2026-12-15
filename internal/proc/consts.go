package proc

import "errors"

var ErrGone = errors.New("proc: process gone")

var errMalformed = errors.New("proc: malformed process record")
