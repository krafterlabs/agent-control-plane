package task

import "testing"

func TestLabelPrefersNameThenRoleThenID(t *testing.T) {
	for _, c := range []struct {
		t    Ticket
		want string
	}{
		{Ticket{ID: "i", Brief: Brief{Name: "n", Role: "r"}}, "n"},
		{Ticket{ID: "i", Brief: Brief{Role: "r"}}, "r"},
		{Ticket{ID: "i"}, "i"},
	} {
		if got := c.t.Label(); got != c.want {
			t.Fatalf("got %q, want %q", got, c.want)
		}
	}
}
