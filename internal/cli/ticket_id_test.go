package cli

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestTicketsAreFoundByAUniquePrefix(t *testing.T) {
	h := newHarness(t)
	if code, _, errs := h.run("role", "orchestrator"); code != ExitOK {
		t.Fatalf("role: %d %q", code, errs)
	}
	var ids []string
	for _, p := range []string{"a.go", "b.go"} {
		code, out, errs := h.run("launch", "--json", "implementer", "--paths", p, "--text", "do "+p)
		if code != ExitOK && code != ExitQueued {
			t.Fatalf("launch: %d %q %q", code, out, errs)
		}
		var rec struct {
			Ticket string `json:"ticket"`
		}
		if err := json.Unmarshal([]byte(out), &rec); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, rec.Ticket)
	}
	short := ids[0][:len(ids[0])-3]
	if strings.HasPrefix(ids[1], short) {
		t.Skip("random IDs share a long prefix")
	}
	code, out, errs := h.run("status", short)
	if code != ExitOK && code != ExitQueued || !strings.HasPrefix(out, ids[0]) {
		t.Fatalf("status by prefix: %d %q %q", code, out, errs)
	}
	if code, _, errs := h.run("status", "T"); code != ExitError || !strings.Contains(errs, "matches 2 tickets") {
		t.Fatalf("an ambiguous prefix must say so: %d %q", code, errs)
	}
	code, out, errs = h.run("close", short, "--dropped", "--reason", "x")
	if code != ExitOK || !strings.Contains(out, "closed "+ids[0]) {
		t.Fatalf("close by prefix: %d %q %q", code, out, errs)
	}
}

func TestFullIDWinsOverAPrefixOfAnotherID(t *testing.T) {
	got, err := matchTicket("T1", []string{"T1", "T12"})
	if err != nil || got != "T1" {
		t.Fatalf("got %q %v", got, err)
	}
}

func TestMatchTicketErrors(t *testing.T) {
	if _, err := matchTicket("T", []string{"T1", "T2", "T3"}); err == nil || !strings.Contains(err.Error(), "matches 3 tickets") {
		t.Fatalf("got %v", err)
	}
	if _, err := matchTicket("X", []string{"T1"}); err == nil || !strings.Contains(err.Error(), "no ticket") {
		t.Fatalf("got %v", err)
	}
	if _, err := matchTicket("", []string{"T1"}); err == nil {
		t.Fatal("an empty ID must not match everything")
	}
}
