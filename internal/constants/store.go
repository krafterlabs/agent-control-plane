package constants

import "time"

const (
	STORE_BUSY_WAIT  = 2 * time.Second
	STORE_BUSY_RETRY = 10 * time.Millisecond
)
