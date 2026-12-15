package install

import (
	"fmt"
	"strings"
)

var Hosts = []Host{
	{Name: "claude", Dir: ".claude", Ext: ".md", SkillsDir: ".claude/skills", HooksFile: ".claude/settings.json",
		Hooks: HookSet("claude", "SubagentStart", "SubagentStop"), Render: renderClaude},
	{Name: "gemini", Dir: ".gemini", Ext: ".md", SkillsDir: ".agents/skills", Render: renderGemini},
	{Name: "cursor", Dir: ".cursor", Ext: ".md", SkillsDir: ".agents/skills", HooksFile: ".cursor/hooks.json",
		Hooks: HookSet("cursor", "subagentStart", "subagentStop"), Render: renderCursor},
	{Name: "codex", Dir: ".codex", Ext: ".toml", SkillsDir: ".agents/skills", HooksFile: ".codex/hooks.json",
		Hooks: HookSet("codex", "SubagentStart", "SubagentStop"), Render: renderCodex},
}

func (h Host) AgentRel(role string) string { return h.Dir + "/agents/acp-" + role + h.Ext }

func renderClaude(r Role) []byte {
	tools := "Read, Grep, Glob, Edit, Write, Bash"
	if r.ReadOnly {
		tools = "Read, Grep, Glob, Bash(acp *)"
	}
	return []byte(fmt.Sprintf("---\nname: acp-%s\ndescription: %s\ntools: %s\n---\n\n%s\n", r.Name, r.Description, tools, r.Body))
}

func renderGemini(r Role) []byte {
	tools := []string{"read_file", "grep_search", "glob", "replace", "write_file", "run_shell_command"}
	if r.ReadOnly {
		tools = []string{"read_file", "grep_search", "glob", "run_shell_command(acp)"}
	}
	var list strings.Builder
	for _, t := range tools {
		list.WriteString("  - " + t + "\n")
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

func tomlString(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(s)
	return `"` + s + `"`
}

func tomlMultiline(s string) string {
	s = strings.NewReplacer(`\`, `\\`, `"""`, `""\"`).Replace(s)
	return "\"\"\"\n" + s + "\n\"\"\""
}
