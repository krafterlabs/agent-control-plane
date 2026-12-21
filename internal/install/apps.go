package install

import (
	"fmt"
	"os"
	"strings"

	"acp/internal/constants"
)

func (l Layout) Apps(roles []Role) []AppInfo {
	out := make([]AppInfo, 0, len(Hosts))
	for _, h := range Hosts {
		n := 0
		for _, r := range roles {
			if _, err := os.Stat(l.abs(h.AgentRel(r.Name))); err == nil {
				n++
			}
		}
		a := AppInfo{Name: h.Name, Roles: fmt.Sprintf("%d/%d", n, len(roles)), Skills: "no", Hooks: "not supported"}
		if _, err := os.Stat(l.abs(h.SkillsDir + "/" + constants.SKILL_WORKER_FILE)); err == nil {
			a.Skills = "yes"
		} else if h.Name == "claude" && n == len(roles) && len(roles) > 0 {
			a.Skills = "yes"
		}
		if h.HooksFile != "" {
			a.Hooks = "no"
			if b, err := os.ReadFile(l.abs(h.HooksFile)); err == nil && hasACPHook(string(b)) {
				a.Hooks = "yes"
			}
		}
		out = append(out, a)
	}
	return out
}

func hasACPHook(body string) bool {
	return strings.Contains(body, acpHookPrefix) || strings.Contains(body, `acp\" hook `)
}
