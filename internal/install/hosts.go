package install

import (
	"fmt"
	"strings"

	"acp/internal/constants"
)

var Hosts = []Host{
	{Name: "claude", Dir: ".claude", Ext: ".md", SkillsDir: ".claude/skills", HooksFile: ".claude/settings.json",
		Hooks: AssetHookSet("claude"), Render: renderClaude},
	{Name: "gemini", Dir: ".gemini", Ext: ".md", SkillsDir: ".agents/skills", Render: renderGemini},
	{Name: "cursor", Dir: ".cursor", Ext: ".md", SkillsDir: ".agents/skills", HooksFile: ".cursor/hooks.json",
		Hooks: AssetHookSet("cursor"), Render: renderCursor},
	{Name: "codex", Dir: ".codex", Ext: ".toml", SkillsDir: ".agents/skills", HooksFile: ".codex/hooks.json",
		Hooks: AssetHookSet("codex"), Render: renderCodex, RulesFile: ".codex/rules/acp.rules"},
}

func (h Host) AgentRel(role string) string { return h.Dir + "/agents/acp-" + role + h.Ext }

func renderClaude(r Role) []byte {
	return []byte(fmt.Sprintf("---\nname: acp-%s\ndescription: %s\ntools: %s\n---\n\n%s\n", r.Name, r.Description, strings.Join(roleTools(r), ", "), r.Body))
}

func renderGemini(r Role) []byte {
	var list strings.Builder
	for _, t := range roleTools(r) {
		name := constants.ROLE_GEMINI_TOOLS[t]
		if r.ReadOnly && t == constants.ROLE_TOOL_BASH {
			name = constants.ROLE_GEMINI_READ_ONLY_SHELL
		}
		list.WriteString("  - " + name + "\n")
	}
	return []byte(fmt.Sprintf("---\nname: acp-%s\ndescription: %s\ntools:\n%s---\n\n%s\n", r.Name, r.Description, list.String(), r.Body))
}

func renderCursor(r Role) []byte {
	return []byte(fmt.Sprintf("---\nname: acp-%s\ndescription: %s\nmodel: inherit\nreadonly: %t\n---\n\n%s\n", r.Name, r.Description, r.ReadOnly, r.Body))
}

func renderCodex(r Role) []byte {
	body := r.Body
	if r.ReadOnly {
		body = "This role is read-only: do not create, edit or delete files.\n\n" + body
	}
	return []byte(fmt.Sprintf("name = %s\ndescription = %s\ndeveloper_instructions = %s\n", tomlString("acp-"+r.Name), tomlString(r.Description), tomlMultiline(body)))
}

func roleTools(r Role) []string {
	switch {
	case r.Tools != nil:
		return r.Tools
	case r.ReadOnly:
		return constants.ROLE_DEFAULT_READ_TOOLS
	}
	return constants.ROLE_DEFAULT_TOOLS
}

func tomlString(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(s)
	return `"` + s + `"`
}

func tomlMultiline(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `"""`, `""\"`).Replace(s)
	return "\"\"\"\n" + s + "\n\"\"\""
}
