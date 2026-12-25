package provider

import (
	"slices"
	"testing"

	"acp/internal/constants"
)

func TestEveryConfigurableAdapterHasALauncher(t *testing.T) {
	for _, name := range constants.PROVIDER_ADAPTERS {
		a, ok := adapters[name]
		if name == "generic" {
			continue
		}
		if !ok || a.Argv == nil || len(a.Flags) == 0 {
			t.Errorf("%s: incomplete adapter entry", name)
		}
	}
	for name := range adapters {
		if !slices.Contains(constants.PROVIDER_ADAPTERS, name) {
			t.Errorf("%s: config rejects this adapter", name)
		}
	}
}
