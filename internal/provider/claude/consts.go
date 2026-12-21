package claude

import "regexp"

const BRIEF_RULE_UNSAFE_CHARS = `,()*?[]{}\`

const navigateFooter = "↑/↓ to navigate"

const confirmFooter = "enter to confirm · esc to"

const paneTailLines = 15

var workerRules = []string{"Bash(acp role *)", "Bash(acp report *)", "Bash(acp status)", "Bash(acp status *)", "Bash(acp help *)", "Bash(acp doctor)", "Bash(acp doctor *)"}

var numberedChoice = regexp.MustCompile(`^\s*❯\s+\d+\.\s`)
