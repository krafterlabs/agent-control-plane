package cli

import "testing"

func TestHookDispatchExitCodes(t *testing.T) {
	h := newHarness(t)
	tests := []struct {
		name string
		args []string
		env  map[string]string
		code int
	}{
		{"wrong argument count", []string{"claude"}, nil, ExitUsage},
		{"unknown event", []string{"claude", "turn-sideways"}, nil, ExitUsage},
		{"turn event outside a worker", []string{"claude", "turn-start"}, map[string]string{"ACP_TICKET": ""}, ExitOK},
		{"turn event with no ledger", []string{"claude", "needs-input"}, map[string]string{"ACP_TICKET": "T9"}, ExitOK},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if code, out := hookRun(h, tc.env, tc.args...); code != tc.code {
				t.Fatalf("%d %q", code, out)
			}
		})
	}
}
