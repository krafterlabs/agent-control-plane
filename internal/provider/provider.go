package provider

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"acp/internal/config"
	"acp/internal/constants"
	"acp/internal/provider/claude"
	"acp/internal/provider/codex"
	"acp/internal/provider/gemini"
	"acp/internal/provider/generic"
	"acp/internal/task"
)

func Primer(t task.Ticket) string {
	return fmt.Sprintf("You are working ACP ticket %s as the %s. Activate the acp-worker skill, run `acp role worker`, stay inside your write scope, and finish with `acp report --evidence ...`. Your ticket id and brief file are already given to you: do not read environment variables to find them. Commands other than `acp role`, `acp report`, `acp status`, `acp help` and `acp doctor` may stop for a human to approve them, so run only what the brief needs, one command per call, with no `;`, `&&` or `|`.", t.ID, t.Brief.Role)
}

func BriefPrompt(path string) string {
	return "Your task brief is in the file " + path + ". Read it first, then follow the acp-worker skill."
}

func Argv(rules *config.Ruleset, briefDir, claudeDir string) func(task.Ticket) []string {
	gen := generic.Argv(rules)
	return func(t task.Ticket) []string {
		r, why := resolve(rules, t.Profile)
		if why != "" {
			return nil
		}
		if len(r.prov.Command) > 0 {
			return gen(t)
		}
		brief := task.BriefFile(briefDir, t.ID)
		sp := Spec{Prompt: BriefPrompt(brief), Primer: Primer(t)}
		if ticketUUID.MatchString(t.ID) {
			sp.Session = t.ID
			sp.Resume = claude.HasSession(claudeDir, t.ID)
		}
		if r.prov.Adapter == "codex" {
			sp.Session, sp.Resume = codex.LoadSession(briefDir, t.ID)
		}
		if sp.Resume {
			sp.Prompt = constants.RESUME_PROMPT_PREFIX + sp.Prompt
		}
		args, err := build(r, brief, sp)
		if err != nil {
			return nil
		}
		return args
	}
}

func (c CanaryResult) OK() bool { return !c.Installed || len(c.Missing) == 0 }

func ExecRunner(ctx context.Context, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput()
	return string(out), err
}

func Canary(ctx context.Context, adapter string, run Runner) (CanaryResult, bool) {
	r, ok := required[adapter]
	if !ok {
		return CanaryResult{}, false
	}
	res := CanaryResult{Adapter: adapter}
	v, err := run(ctx, r.Bin, "--version")
	if errors.Is(err, exec.ErrNotFound) {
		return res, true
	}
	res.Installed = true
	if err == nil {
		res.Version = versionLine(v)
	}
	help, _ := run(ctx, r.Bin, "--help")
	for _, f := range r.Flags {
		if !strings.Contains(help, f) {
			res.Missing = append(res.Missing, f)
		}
	}
	return res, true
}

func Launchable(rules *config.Ruleset, lookPath func(string) (string, error)) func(profile string) string {
	return func(name string) string {
		r, why := resolve(rules, name)
		if why != "" {
			return why
		}
		if len(r.prov.Command) > 0 {
			return ""
		}
		if _, err := build(r, "", Spec{Prompt: "x", Primer: "x"}); err != nil {
			return err.Error()
		}
		bin := required[r.prov.Adapter].Bin
		if _, err := lookPath(bin); err != nil {
			return bin + constants.SKIP_NOT_INSTALLED_SUFFIX
		}
		return ""
	}
}

func ForeignNames(rules *config.Ruleset) map[string][]string {
	out := map[string][]string{}
	for name, p := range rules.Providers {
		switch {
		case p.Adapter == "claude" || p.Adapter == "gemini" || p.Adapter == "codex":
			out[name] = []string{p.Adapter}
		}
	}
	return out
}

func resolve(rules *config.Ruleset, profile string) (resolved, string) {
	prof, ok := rules.Profiles[profile]
	if !ok {
		return resolved{}, "unknown profile"
	}
	prov, ok := rules.Providers[prof.Provider]
	if !ok {
		return resolved{}, "unknown provider"
	}
	r := resolved{prov: prov, prof: prof, model: prof.Model}
	if prof.ModelRef != "" {
		if r.model = rules.Models[prof.ModelRef]; r.model == "" {
			r.modelErr = fmt.Sprintf("model_ref %q is not resolved (set models.%s)", prof.ModelRef, prof.ModelRef)
		}
	}
	return r, ""
}

func build(r resolved, briefFile string, sp Spec) ([]string, error) {
	if r.modelErr != "" {
		return nil, errors.New(r.modelErr)
	}
	sp.Model, sp.Effort, sp.Access = r.model, r.prof.Effort, r.prof.Access
	switch r.prov.Adapter {
	case "claude":
		return claude.Argv(sp, briefFile)
	case "gemini":
		return gemini.Argv(sp)
	case "codex":
		return codex.Argv(sp)
	}
	return nil, fmt.Errorf("adapter %q has no launcher yet (set providers.%s.command)", r.prov.Adapter, r.prof.Provider)
}

var required = map[string]struct {
	Bin   string
	Flags []string
}{
	"claude": {"claude", claude.RequiredFlags},
	"gemini": {"gemini", gemini.RequiredFlags},
	"codex":  {"codex", codex.RequiredFlags},
}

func versionLine(out string) string {
	for _, line := range strings.Split(out, "\n") {
		if versionNumber.MatchString(line) {
			return strings.TrimSpace(line)
		}
	}
	return ""
}

var ticketUUID = regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$`)
