package claude

import "regexp"

const BRIEF_RULE_UNSAFE_CHARS = `,()*?[]{}\`

const navigateFooter = "↑/↓ to navigate"

const confirmFooter = "enter to confirm · esc to"

const paneTailLines = 15

var numberedChoice = regexp.MustCompile(`^\s*❯\s+\d+\.\s`)
