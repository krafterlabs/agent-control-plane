package constants

import "time"

const (
	MESSAGE_PENDING   = "pending"
	MESSAGE_SENDING   = "sending"
	MESSAGE_DELIVERED = "delivered"
	MESSAGE_FAILED    = "failed"

	MESSAGE_SEND_TIMEOUT = 2 * time.Minute

	MESSAGE_MAX_BYTES = 4 << 10
	MESSAGE_PREFIX    = "[acp message from your orchestrator] "
	MESSAGE_EVENT     = "message"
)
