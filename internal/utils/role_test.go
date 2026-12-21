package utils

import "testing"

func TestSessionRole(t *testing.T) {
	for in, want := range map[string]string{"driver": "worker", "worker": "worker", "orchestrator": "orchestrator", "implementer": "implementer", "": ""} {
		if got := SessionRole(in); got != want {
			t.Errorf("SessionRole(%q) = %q, want %q", in, got, want)
		}
	}
}
