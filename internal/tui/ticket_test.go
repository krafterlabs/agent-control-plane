package tui

import "testing"

func TestTicketLabelNeverShowsTheIDWhenThereIsAName(t *testing.T) {
	for _, c := range []struct {
		t    Ticket
		want string
	}{
		{Ticket{ID: "01a282d8", Name: "parser", Role: "implementer"}, "parser"},
		{Ticket{ID: "01a282d8", Role: "implementer"}, "implementer"},
		{Ticket{ID: "01a282d8"}, "01a282d8"},
	} {
		if got := c.t.Label(); got != c.want {
			t.Fatalf("got %q, want %q", got, c.want)
		}
	}
}
