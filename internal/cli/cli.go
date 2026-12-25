package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/session"
	"acp/internal/store"
	"acp/internal/utils"
)

func DefaultIO() IO {
	return IO{Out: os.Stdout, Err: os.Stderr, In: os.Stdin, Getenv: os.Getenv, Pid: os.Getpid(), Proc: session.ProcFS{}}
}

func Run(args []string, io IO) int {
	if len(args) == 0 || isHelpFlag(args[0]) {
		fmt.Fprint(io.Out, topHelp())
		return ExitOK
	}
	if args[0] == "help" {
		if len(args) == 2 && args[1] == "--json" {
			b, err := helpManifest()
			if err != nil {
				fmt.Fprintf(io.Err, "acp: %v\n", err)
				return ExitError
			}
			fmt.Fprintf(io.Out, "%s\n", b)
			return ExitOK
		}
		if len(args) == 1 {
			fmt.Fprint(io.Out, topHelp())
			return ExitOK
		}
		args = []string{args[1], "-h"}
	}
	ctx := context.Background()
	runArgs := append([]string(nil), args...)
	cmd, rest := args[0], args[1:]
	if len(rest) > 0 && isHelpFlag(rest[0]) && cmd == "hook" {
		printHelp(io.Out, cmd, nil)
		return ExitOK
	}

	if cmd == constants.COMPLETION_HIDDEN_COMMAND {
		return runComplete(rest, io)
	}
	if real, ok := constants.CLI_ALIASES[cmd]; ok {
		cmd = real
	}
	if migrates(cmd, rest) {
		if note, err := app.Migrate(ctx, io.Getenv); err != nil {
			fmt.Fprintf(io.Err, "acp: %v\n", err)
		} else if note != "" {
			fmt.Fprintf(io.Err, "acp: %s\n", note)
		}
	}
	var code int
	var err error
	handler, ok := commands[cmd]
	if !ok {
		err := fmt.Errorf("unknown command %q; run 'acp help' for the list", cmd)
		fmt.Fprintf(io.Err, "acp: %v\n", err)
		printErrorJSON(io, runArgs, cmd, err, ExitUsage, "usage")
		return ExitUsage
	}
	code, err = handler(ctx, rest, io)
	if errors.Is(err, errHelpShown) {
		return ExitOK
	}
	if err != nil {
		var ue usageError
		if errors.As(err, &ue) {
			fmt.Fprintf(io.Err, "acp %s: %v\n", cmd, err)
			printErrorJSON(io, runArgs, cmd, err, ExitUsage, "usage")
			return ExitUsage
		}
		fmt.Fprintf(io.Err, "acp %s: %v\n", cmd, err)
		if code == ExitOK {
			code = ExitError
		}
		printErrorJSON(io, runArgs, cmd, err, code, "error")
	}
	return code
}

var commands = map[string]func(context.Context, []string, IO) (int, error){
	"role": cmdRole, "launch": cmdLaunch, "status": cmdStatus, "watch": cmdWatch, "report": cmdReport,
	"close": cmdClose, "send": cmdSend, "schedule": cmdSchedule, "stop": cmdStop, "state": cmdState, "doctor": cmdDoctor,
	"quota": cmdQuota, "rework": cmdRework, "tick": cmdTick, "hook": cmdHook, "setup": cmdSetup,
	"dashboard": cmdDashboard, "version": cmdVersion, "config": cmdConfig,
	"roles": cmdRoles, "pause": cmdPause, "resume": cmdResume, "priority": cmdPriority, "handover": cmdHandover, "graph": cmdGraph, "completion": cmdCompletion, "update": cmdUpdate,
}

func (u usageError) Error() string { return u.msg }

func newFlags(name string, io IO) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Err)
	fs.Usage = func() {}
	return fs
}

func parse(fs *flag.FlagSet, io IO, args []string) error {
	if io.probe != nil {
		io.probe(fs)
		return errHelpShown
	}
	for _, a := range args {
		if a == "--" {
			break
		}
		if isHelpFlag(a) {
			printHelp(io.Out, fs.Name(), fs)
			return errHelpShown
		}
	}

	var flags, pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			pos = append(pos, args[i:]...)
			break
		}
		if strings.HasPrefix(a, "-") && a != "-" && !isProse(a) && !(isNegativeNumber(a) && fs.Lookup(strings.TrimLeft(a, "-")) == nil) {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && needsValue(fs, a) && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	if len(pos) > 0 && isProse(pos[0]) {
		flags = append(flags, "--")
	}
	if err := fs.Parse(append(flags, pos...)); err != nil {
		return usageError{err.Error()}
	}
	return nil
}

func isProse(a string) bool {
	name, _, _ := strings.Cut(a, "=")
	return strings.ContainsAny(name, " \t\n")
}

func needsValue(fs *flag.FlagSet, a string) bool {
	f := fs.Lookup(strings.TrimLeft(a, "-"))
	if f == nil {
		return false
	}
	return !isBoolFlag(f)
}

func printJSON(io IO, v any) {
	enc := json.NewEncoder(io.Out)
	enc.SetIndent("", "  ")
	enc.Encode(v)
}

func caller(ctx context.Context, a *app.App, io IO) (string, error) {
	s, err := a.Sess.Caller(ctx, io.Proc, io.Pid)
	if err != nil {
		return "", err
	}
	return s.ID, nil
}

func orchestrator(ctx context.Context, a *app.App, io IO) (string, error) {
	s, err := a.Sess.Caller(ctx, io.Proc, io.Pid)
	if err != nil {
		return "", err
	}
	if s.Role != "orchestrator" {
		return "", fmt.Errorf("session %s is enrolled as %q; launching and closing need the orchestrator role (acp role orchestrator)", s.ID, utils.SessionRole(s.Role))
	}
	return s.ID, nil
}

func cmdRole(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("role", io)
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() == 0 {
		return showRole(ctx, io, *asJSON)
	}
	role := utils.SessionRole(fs.Arg(0))
	if fs.NArg() != 1 || (role != constants.SESSION_ROLE_WORKER && role != constants.SESSION_ROLE_ORCHESTRATOR) {
		return ExitUsage, usageError{"usage: acp role [worker|orchestrator]"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	s, err := a.Sess.EnrollCaller(ctx, io.Proc, io.Pid, role)
	if err != nil {
		return ExitError, err
	}
	caps := capabilities(s.Role)
	if *asJSON {
		printJSON(io, map[string]any{"session": s.ID, "role": s.Role, "capabilities": caps})
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "enrolled %s as %s\ncapabilities: %s\n", s.ID, s.Role, strings.Join(caps, ", "))
	return ExitOK, nil
}

func capabilities(role string) []string {
	if role == "orchestrator" {
		return []string{"launch", "status", "report", "close", "rework", "send"}
	}
	return []string{"status", "report"}
}

func migrates(cmd string, rest []string) bool {
	sub := ""
	for _, a := range rest {
		if !strings.HasPrefix(a, "-") {
			sub = a
			break
		}
	}
	switch cmd {
	case "role", "report", "close", "send", "rework", "tick", "pause", "resume", "priority", "handover":
		return true
	case "launch":
		return !hasFlag(rest, "preview")
	case "config":
		return sub == "init" || sub == "set" || sub == "edit"
	case "schedule":
		return sub == "remove"
	case "roles":
		return sub == "add" || sub == "edit" || sub == "remove" || sub == "restore"
	case "setup":
		return !hasFlag(rest, "home", "plan", "dry-run")
	}
	return false
}

func hasFlag(args []string, names ...string) bool {
	for _, a := range args {
		if a == "--" {
			return false
		}
		name, _, _ := strings.Cut(strings.TrimLeft(a, "-"), "=")
		for _, n := range names {
			if strings.HasPrefix(a, "-") && name == n {
				return true
			}
		}
	}
	return false
}

func isNegativeNumber(s string) bool {
	if len(s) < 2 || s[0] != '-' {
		return false
	}
	for _, r := range s[1:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func showRole(ctx context.Context, io IO, asJSON bool) (int, error) {
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	var s store.Session
	if a.Store != nil {
		s, err = a.Sess.Caller(ctx, io.Proc, io.Pid)
	}
	switch {
	case a.Store == nil || errors.Is(err, session.ErrUnknownCaller):
		if asJSON {
			printJSON(io, map[string]any{"role": ""})
		} else {
			fmt.Fprintln(io.Out, "not enrolled; run acp role worker (to do work) or acp role orchestrator (to delegate)")
		}
		return ExitOK, nil
	case err != nil:
		return ExitError, err
	}
	s.Role = utils.SessionRole(s.Role)
	caps := capabilities(s.Role)
	if asJSON {
		printJSON(io, map[string]any{"session": s.ID, "role": s.Role, "capabilities": caps})
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "enrolled as %s\ncapabilities: %s\n", s.Role, strings.Join(caps, ", "))
	return ExitOK, nil
}
