package generic

import (
	"reflect"
	"testing"

	"acp/internal/config"
	"acp/internal/task"
)

func TestArgv(t *testing.T) {
	rules, err := config.Parse([]byte(`version: 1
providers:
  custom:
    adapter: generic
    max_sessions: 1
    command: ["sh", "-c", "echo hi"]
profiles:
  gen: {provider: custom, model: any, access: scoped_write}
routes:
  implementer:
    small: [gen]
    normal: [gen]
    complex: [gen]
`))
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		prov string
		want []string
	}{
		{"configured command", "custom", []string{"sh", "-c", "echo hi"}},
		{"unknown provider", "ghost", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Argv(rules)(task.Ticket{Provider: tc.prov, Brief: task.Brief{Text: "SECRET BRIEF"}})
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("got %q", got)
			}
		})
	}
	a := Argv(rules)(task.Ticket{Provider: "custom"})
	a[0] = "mutated"
	if b := Argv(rules)(task.Ticket{Provider: "custom"}); b[0] != "sh" {
		t.Fatal("command slice must be copied")
	}
}
