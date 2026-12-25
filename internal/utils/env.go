package utils

import (
	"os"
	"strings"

	"acp/internal/constants"
)

func ChildEnv() []string {
	strip := map[string]bool{
		constants.ENV_ACP_TICKET:     true,
		constants.ENV_ACP_ROLE:       true,
		constants.ENV_ACP_ATTEMPT:    true,
		constants.ENV_ACP_BRIEF_FILE: true,
	}
	var out []string
	for _, kv := range os.Environ() {
		key, _, _ := strings.Cut(kv, "=")
		if strip[key] {
			continue
		}
		out = append(out, kv)
	}
	return out
}
