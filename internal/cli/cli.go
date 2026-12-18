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
	"acp/internal/session"
	"acp/internal/store"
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

	switch cmd {
	case "pick":
		cmd = "launch"
	case "queue":
		cmd = "status"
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
	switch cmd {
	case "role":
		code, err = cmdRole(ctx, rest, io)
	case "launch":
		code, err = cmdLaunch(ctx, rest, io)
	case "status":
		code, err = cmdStatus(ctx, rest, io)
	case "watch":
		code, err = cmdWatch(ctx, rest, io)
	case "report":
		code, err = cmdReport(ctx, rest, io)
	case "close":
		code, err = cmdClose(ctx, rest, io)
	case "send":
		code, err = cmdSend(ctx, rest, io)
	case "stop":
		code, err = cmdStop(ctx, rest, io)
	case "state":
		code, err = cmdState(ctx, rest, io)
	case "doctor":
		code, err = cmdDoctor(ctx, rest, io)
	case "quota":
		code, err = cmdQuota(ctx, rest, io)
	case "rework":
		code, err = cmdRework(ctx, rest, io)
	case "tick":
		code, err = cmdTick(ctx, rest, io)
	case "hook":
		code, err = cmdHook(ctx, rest, io)
	case "setup":
		code, err = cmdSetup(ctx, rest, io)
	case "tui":
		code, err = cmdTUI(ctx, rest, io)
	case "dashboard":
		code, err = cmdDashboard(ctx, rest, io)
	case "version", "--version":
		code, err = cmdVersion(ctx, rest, io)
	case "config":
		code, err = cmdConfig(ctx, rest, io)
	case "roles":
		code, err = cmdRoles(ctx, rest, io)
	case "graph":
		code, err = cmdGraph(ctx, rest, io)
	case "completion":
		code, err = cmdCompletion(ctx, rest, io)
	case "update":
		code, err = cmdUpdate(ctx, rest, io)
	default:
		err := fmt.Errorf("unknown command %q; run 'acp help' for the list", cmd)
		fmt.Fprintf(io.Err, "acp: %v\n", err)
		printErrorJSON(io, runArgs, cmd, err, ExitUsage, "usage")
		return ExitUsage
	}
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

func (u usageError) Error() string { return u.msg }

func newFlags(name string, io IO) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Err)
	fs.Usage = func() {}
	return fs
}

func parse(fs *flag.FlagSet, io IO, args []string) error {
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
		if strings.HasPrefix(a, "-") && a != "-" && !(isNegativeNumber(a) && fs.Lookup(strings.TrimLeft(a, "-")) == nil) {
			flags = append(flags, a)
			if !strings.Contains(a, "=") && needsValue(fs, a) && i+1 < len(args) {
				i++
				flags = append(flags, args[i])
			}
		} else {
			pos = append(pos, a)
		}
	}
	if err := fs.Parse(append(flags, pos...)); err != nil {
		return usageError{err.Error()}
	}
	return nil
}

func needsValue(fs *flag.FlagSet, a string) bool {
	f := fs.Lookup(strings.TrimLeft(a, "-"))
	if f == nil {
		return false
	}
	if b, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && b.IsBoolFlag() {
		return false
	}
	return true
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
		return "", fmt.Errorf("session %s is enrolled as %q; launching and closing need the orchestrator role (acp role orchestrator)", s.ID, s.Role)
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
	if fs.NArg() != 1 || (fs.Arg(0) != "driver" && fs.Arg(0) != "orchestrator") {
		return ExitUsage, usageError{"usage: acp role [driver|orchestrator]"}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	s, err := a.Sess.EnrollCaller(ctx, io.Proc, io.Pid, fs.Arg(0))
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
	case "role", "report", "close", "send", "rework", "tick", "tui":
		return true
	case "launch":
		return !hasFlag(rest, "preview")
	case "config":
		return sub == "init" || sub == "set" || sub == "edit"
	case "roles":
		return sub == "add" || sub == "edit"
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
			fmt.Fprintln(io.Out, "not enrolled; run acp role driver (to do work) or acp role orchestrator (to delegate)")
		}
		return ExitOK, nil
	case err != nil:
		return ExitError, err
	}
	caps := capabilities(s.Role)
	if asJSON {
		printJSON(io, map[string]any{"session": s.ID, "role": s.Role, "capabilities": caps})
		return ExitOK, nil
	}
	fmt.Fprintf(io.Out, "enrolled as %s\ncapabilities: %s\n", s.Role, strings.Join(caps, ", "))
	return ExitOK, nil
}
