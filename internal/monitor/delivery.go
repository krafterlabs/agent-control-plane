package monitor

import (
	"errors"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
)

func Delivery(t task.Ticket, rows map[string]store.ActivityRow, m store.MessageRow) (bool, string) {
	if t.State != task.Running && t.State != task.Reported {
		if live(t.State) {
			return false, ""
		}
		return false, fmt.Sprintf("ticket is %s", t.State)
	}
	if m.Attempt != t.Attempt {
		return false, "ticket was relaunched after the message was sent"
	}
	r, ok := hookRow(t, rows)
	return ok && r.State == constants.ACTIVITY_IDLE, ""
}

func ValidateMessage(text string) error {
	switch {
	case strings.TrimSpace(text) == "":
		return errors.New("message is empty")
	case len(text) > constants.MESSAGE_MAX_BYTES:
		return fmt.Errorf("message is %d bytes; the limit is %d", len(text), constants.MESSAGE_MAX_BYTES)
	case !utf8.ValidString(text):
		return errors.New("message is not valid UTF-8")
	}
	for _, r := range text {
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return fmt.Errorf("message contains control character %U; send one line of plain text", r)
		}
	}
	return nil
}
