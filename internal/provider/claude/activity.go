package claude

import (
	"strings"

	"acp/internal/constants"
)

func PaneHint(text string) string {
	lines := strings.Split(strings.TrimRight(text, "\n "), "\n")
	if len(lines) > paneTailLines {
		lines = lines[len(lines)-paneTailLines:]
	}
	for _, l := range lines {
		if strings.Contains(l, navigateFooter) || strings.HasPrefix(strings.TrimSpace(l), confirmFooter) || numberedChoice.MatchString(l) {
			return constants.ACTIVITY_WAITING_INPUT
		}
	}
	return ""
}
