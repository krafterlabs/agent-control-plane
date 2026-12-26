package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"

	"acp/internal/constants"
)

var errHelpShown = fmt.Errorf("help shown")

var helpGroups = []string{"Start here", "Work on tickets", "Providers", "Session and tools"}

var commandTable = []helpEntry{
	{"doctor", "Start here", "", "Check ruleset, ledger, tmux, provider flags and PATH", "acp doctor [--json]", "acp doctor --json"},
	{"setup", "Start here", " -g", "Install agents, skills and hooks for every host (--plan to preview, --rollback to undo)", "acp setup -g [--plan|--rollback] [--json]  |  acp setup --home DIR --plan|--apply|--rollback [--json]", "acp setup -g --plan"},
	{"dashboard", "Start here", "", "Serve the web dashboard on the local machine", "acp dashboard [--port N] [--open] [--json] [--actions | --ensure]", "acp dashboard --ensure --open"},
	{"launch", "Work on tickets", "", "Submit a ticket or preview its routing; --wait blocks until it is reported", "acp launch [--preview | --wait [--timeout D]] ROLE[/KIND] [PRIORITY] (--brief FILE | --text TEXT) [flags]", "acp launch --wait --timeout 20m implementer --paths 'internal/cli/**' --text \"Add flag tests\""},
	{"status", "Work on tickets", " [TICKET]", "Show one ticket or the queue", "acp status [TICKET [--detail]] [--json]; TICKET is a ticket name", "acp status --json"},
	{"watch", "Work on tickets", " [TICKET...]", "Poll state and activity until each watched ticket is finished or waiting on its owner", "acp watch [--json] [--interval 5s] [--stall 10m] [--timeout D | --follow] [TICKET...]", "acp watch --interval 5s --stall 10m"},
	{"graph", "Work on tickets", "", "Show the ticket dependency graph", "acp graph [--mermaid | --dot | --json | --layers]", "acp graph --layers"},
	{"report", "Work on tickets", " [TICKET]", "Report work done with verification evidence (TICKET defaults to $ACP_TICKET)", "acp report [--json] [TICKET] --evidence TEXT", "acp report parser --evidence \"go test ./... passed\""},
	{"close", "Work on tickets", " [TICKET]", "Accept, fail or drop a ticket (orchestrator; TICKET defaults to $ACP_TICKET)", "acp close [--json] [TICKET] [--failed|--dropped --reason TEXT [--operator]]", "acp close parser --failed --reason \"tests failed\""},
	{"rework", "Work on tickets", " [TICKET]", "Requeue a closed, failed or stale ticket (orchestrator; TICKET defaults to $ACP_TICKET)", "acp rework [--json] [TICKET]", "acp rework parser"},
	{"send", "Work on tickets", " TICKET MESSAGE", "Send one line to a running worker at its next idle turn (orchestrator, ticket owner)", "acp send [--json] TICKET MESSAGE", "acp send parser use the v2 client, not v1"},
	{"schedule", "Work on tickets", "", "List or remove recurring tickets (create one with acp launch --every)", "acp schedule [--json] [list] | acp schedule remove NAME", "acp schedule list"},
	{"stop", "Work on tickets", " (--all|TICKET...)", "Force-stop queued or live tickets you own: kills the worker and drops the ticket (orchestrator)", "acp stop [--json] --reason TEXT (TICKET... | --all)", "acp stop --reason \"superseded\" parser"},
	{"pause", "Work on tickets", " [TICKET...]", "Hold queued tickets, or the whole queue; running work is not touched", "acp pause [--json] [--operator] (TICKET... | --queue)", "acp pause parser"},
	{"handover", "Work on tickets", " TICKET...", "Give an ended orchestrator's tickets to a live one, with --to SESSION (operator)", "acp handover [--json] --to SESSION TICKET...", "acp handover --to ext-1234 parser"},
	{"resume", "Work on tickets", " [TICKET...]", "Release held tickets or the paused queue", "acp resume [--json] [--operator] (TICKET... | --queue)", "acp resume --operator --queue"},
	{"priority", "Work on tickets", " TICKET LEVEL", "Change a queued ticket's place in line", "acp priority [--json] [--operator] TICKET low|normal|high", "acp priority parser high"},
	{"quota", "Providers", "", "Show how much of each provider's quota is used (read automatically)", "acp quota [status] [--json] [--refresh]", "acp quota"},
	{"role", "Session and tools", "", "Enroll this process as a session role: worker (do a ticket) or orchestrator (launch and close)", "acp role [--json] worker|orchestrator", "acp role orchestrator"},
	{"state", "Session and tools", "", "Show control-plane state and agent activity (human or --json)", "acp state [--json]", "acp state --json"},
	{"tick", "Session and tools", "", "Run one scheduler pass (reconcile, admit, deliver messages)", "acp tick [--json]", "acp tick --json"},
	{"version", "Session and tools", "", "Print the version", "acp version [--json]", "acp version --json"},
	{"completion", "Session and tools", " SHELL", "Install shell completions for bash, zsh or fish (prints the script when piped or with --print)", "acp completion [--print] bash|zsh|fish  (prints a script for people; no JSON output)", "acp completion zsh"},
	{"update", "Session and tools", "", "Check for or install a newer acp release", "acp update [--check] [--force] [--json]", "acp update --check"},
	{"config", "Session and tools", "", "Show, validate, edit or update config.yml", "acp config [show|path|validate|init|set KEY VAL|unset KEY|edit]", "acp config set retention_days 30"},
	{"roles", "Session and tools", "", "List, show, add, edit or remove the agent roles you can launch (implementer, researcher, ...)", "acp roles [list|path|show NAME|add NAME|edit NAME|remove NAME|restore NAME]", "acp roles list"},
	{"hook", "", "", "Ingest a host hook payload from stdin: subagents, advisor, or a worker's turn activity (called by installed hooks)", "acp hook PROVIDER subagent-start|subagent-stop|advisor|turn-start|turn-end|needs-input", "echo '{\"session_id\":\"s\",\"agent_id\":\"a\"}' | acp hook claude subagent-start"},
}

func topHelp() string {
	var b strings.Builder
	b.WriteString("acp - local control plane for coding agents\n\n")
	b.WriteString("Usage: acp <command> [options]\n       acp help <command>     show details for one command\n")
	for _, g := range helpGroups {
		fmt.Fprintf(&b, "\n%s:\n", g)
		for _, e := range commandTable {
			if e.Group == g {
				fmt.Fprintf(&b, "  %-22s %s\n", e.Name+e.Args, e.Desc)
				for _, a := range aliasesOf(e.Name) {
					fmt.Fprintf(&b, "    alias: %s\n", a)
				}
			}
		}
	}
	b.WriteString("\nExit codes: 0 ok, 1 error, 2 usage, 3 ticket queued.\nRun 'acp <command> -h' for the flags of one command.\n")
	return b.String()
}

func helpEntryFor(name string) (helpEntry, bool) {
	if real, ok := constants.CLI_ALIASES[name]; ok {
		name = real
	}
	for _, e := range commandTable {
		if e.Name == name {
			return e, true
		}
	}
	return helpEntry{}, false
}

func printHelp(w io.Writer, name string, fs *flag.FlagSet) {
	e, ok := helpEntryFor(name)
	if !ok {
		return
	}
	fmt.Fprintf(w, "%s\n\nUsage:\n  %s\n", e.Desc, e.Usage)
	for _, a := range aliasesOf(e.Name) {
		fmt.Fprintf(w, "\nAlias:\n  acp %s\n", a)
	}
	if fs != nil {
		anyFlag := false
		fs.VisitAll(func(*flag.Flag) { anyFlag = true })
		if anyFlag {
			fmt.Fprint(w, "\nFlags:\n")
			prev := fs.Output()
			fs.SetOutput(w)
			fs.PrintDefaults()
			fs.SetOutput(prev)
		}
	}
	fmt.Fprintf(w, "\nExample:\n  %s\n", e.Example)
}

func aliasesOf(name string) []string {
	out := []string{}
	for alias, real := range constants.CLI_ALIASES {
		if real == name && !strings.HasPrefix(alias, "-") {
			out = append(out, alias)
		}
	}
	slices.Sort(out)
	return out
}

func isHelpFlag(a string) bool {
	return a == "-h" || a == "--help" || a == "-help"
}

func helpManifest() ([]byte, error) {
	type flagInfo struct {
		Name    string `json:"name"`
		Type    string `json:"type"`
		Default string `json:"default"`
		Usage   string `json:"usage"`
	}
	type command struct {
		Name        string     `json:"name"`
		Group       string     `json:"group"`
		Description string     `json:"description"`
		Usage       string     `json:"usage"`
		Example     string     `json:"example"`
		Aliases     []string   `json:"aliases"`
		Flags       []flagInfo `json:"flags"`
	}
	cmds := make([]command, 0, len(commandTable))
	for _, e := range commandTable {
		flags := []flagInfo{}
		for _, f := range commandFlagSet(e.Name) {
			kind := "value"
			if isBoolFlag(f) {
				kind = "bool"
			}
			flags = append(flags, flagInfo{f.Name, kind, f.DefValue, f.Usage})
		}
		cmds = append(cmds, command{e.Name, e.Group, e.Desc, e.Usage, e.Example, aliasesOf(e.Name), flags})
	}
	return json.MarshalIndent(map[string]any{
		"commands": cmds,
		"exit_codes": map[string]string{
			"0": "ok",
			"1": "error or refused",
			"2": "usage",
			"3": "ticket queued",
		},
	}, "", "  ")
}
