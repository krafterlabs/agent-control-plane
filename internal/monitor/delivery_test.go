package monitor

import (
	"strings"
	"testing"
	"time"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
)

func TestDeliveryWaitsForAVerifiedIdleTurn(t *testing.T) {
	now := time.UnixMilli(1_700_000_000_000)
	running := task.Ticket{ID: "T1", State: task.Running, Attempt: "a2"}
	msg := store.MessageRow{Ticket: "T1", Attempt: "a2"}
	row := func(state, attempt string) map[string]store.ActivityRow {
		return map[string]store.ActivityRow{"T1": {Ticket: "T1", Attempt: attempt, State: state, TS: now}}
	}
	cases := []struct {
		name    string
		ticket  task.Ticket
		rows    map[string]store.ActivityRow
		msg     store.MessageRow
		deliver bool
		fail    string
	}{
		{"idle from a hook", running, row(constants.ACTIVITY_IDLE, "a2"), msg, true, ""},
		{"reported and idle", task.Ticket{ID: "T1", State: task.Reported, Attempt: "a2"}, row(constants.ACTIVITY_IDLE, "a2"), msg, true, ""},
		{"working", running, row(constants.ACTIVITY_WORKING, "a2"), msg, false, ""},
		{"waiting for a human", running, row(constants.ACTIVITY_WAITING_INPUT, "a2"), msg, false, ""},
		{"no hook reading yet", running, nil, msg, false, ""},
		{"idle from an earlier attempt", running, row(constants.ACTIVITY_IDLE, "a1"), msg, false, ""},
		{"message for an earlier attempt", running, row(constants.ACTIVITY_IDLE, "a2"), store.MessageRow{Ticket: "T1", Attempt: "a1"}, false, "relaunched"},
		{"ticket closed", task.Ticket{ID: "T1", State: task.Closed, Attempt: "a2"}, row(constants.ACTIVITY_IDLE, "a2"), msg, false, "closed"},
		{"ticket uncertain", task.Ticket{ID: "T1", State: task.Uncertain, Attempt: "a2"}, row(constants.ACTIVITY_IDLE, "a2"), msg, false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			deliver, fail := Delivery(c.ticket, c.rows, c.msg)
			if deliver != c.deliver || (c.fail == "") != (fail == "") || !strings.Contains(fail, c.fail) {
				t.Fatalf("got deliver=%v fail=%q, want deliver=%v fail~%q", deliver, fail, c.deliver, c.fail)
			}
		})
	}
}

func TestMessageTextRules(t *testing.T) {
	for _, c := range []struct {
		text string
		ok   bool
	}{
		{"use the v2 API for the client", true},
		{"naïve café, ünïcode is fine", true},
		{"", false},
		{"   ", false},
		{"two\nlines", false},
		{"carriage\rreturn", false},
		{"escape \x1b[31m red", false},
		{"bell\a", false},
		{"bad utf8 \xff", false},
		{"bidi ‮ override", false},
		{strings.Repeat("a", constants.MESSAGE_MAX_BYTES), true},
		{strings.Repeat("a", constants.MESSAGE_MAX_BYTES+1), false},
	} {
		if err := ValidateMessage(c.text); (err == nil) != c.ok {
			t.Errorf("%q: err %v, want ok=%v", c.text, err, c.ok)
		}
	}
}
