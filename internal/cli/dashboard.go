package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"syscall"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/dashproc"
	"acp/internal/dashserver"
	"acp/internal/types"
	"acp/web"
)

var (
	dashboardServe      = dashserver.Serve
	dashboardNewRunner  = dashserver.NewExecRunner
	dashboardPage       = web.Index
	dashboardGetpid     = os.Getpid
	dashboardAssets     = web.Assets
	dashboardExecutable = os.Executable
	dashboardOpen       = dashOpenBrowser
	dashboardGOOS       = runtime.GOOS
	dashboardContext    = func() (context.Context, context.CancelFunc) {
		stop := []os.Signal{os.Interrupt, syscall.SIGTERM}
		if !signal.Ignored(syscall.SIGHUP) {
			stop = append(stop, syscall.SIGHUP)
		}
		return signal.NotifyContext(context.Background(), stop...)
	}
)

func cmdDashboard(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("dashboard", io)
	portFlag := fs.Int("port", -1, "TCP port (default: dashboard.port, 6900)")
	if f := fs.Lookup("port"); f != nil {
		f.DefValue = ""
	}
	open := fs.Bool("open", false, "open the URL in a browser")
	asJSON := fs.Bool("json", false, "JSON output")
	ensure := fs.Bool("ensure", false, "start the dashboard in the background if it is not already running")
	stopIt := fs.Bool("stop", false, "stop the background dashboard")
	actions := fs.Bool("actions", false, "let the page accept, stop, rework, message and launch; run it from your own terminal")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{constants.DASHBOARD_USAGE}
	}
	portSet := false
	fs.Visit(func(f *flag.Flag) { portSet = portSet || f.Name == "port" })
	if *stopIt {
		if err := refuseManagedWorker(ctx, io); err != nil {
			return ExitError, err
		}
		return dashStopRecorded(io)
	}
	paths, err := app.ResolvePaths(io.Getenv)
	if err != nil {
		return ExitError, err
	}
	rules, err := app.ProvideRules(paths)
	if err != nil {
		return ExitError, err
	}
	port := rules.Dashboard.Port
	if portSet {
		port = *portFlag
	}
	if port < 1 || port > 65535 {
		return ExitUsage, usageError{fmt.Sprintf(constants.DASHBOARD_ERR_PORT_RANGE_FMT, port)}
	}
	if *actions {
		if *ensure || *open {
			return ExitUsage, usageError{constants.DASHBOARD_ERR_ACTIONS_MODE}
		}
		if err := refuseNonOperator(ctx, io); err != nil {
			return ExitError, err
		}
	}
	if *ensure {
		return dashEnsure(port, portSet, *open, *asJSON, io)
	}
	statePath, err := dashStateFilePath(io.Getenv)
	if err != nil {
		return ExitError, err
	}
	if *actions {
		if st, ok, err := dashproc.Load(statePath); err == nil && ok && st.Port == port && !st.Actions {
			if _, err := dashproc.Stop(statePath); err != nil {
				return ExitError, err
			}
		}
	}
	myPid := dashboardGetpid()
	defer dashproc.DropIfMine(statePath, myPid)
	bin, err := dashboardExecutable()
	if err != nil {
		return ExitError, err
	}
	bind := constants.DASHBOARD_WANT_HOST_PREFIX
	cfg := types.DashConfig{Port: port}
	fragment := ""
	if *actions {
		secret := make([]byte, constants.DASHBOARD_CODE_BYTES)
		if _, err := rand.Read(secret); err != nil {
			return ExitError, err
		}
		cfg.Code = hex.EncodeToString(secret)
		fragment = "#code=" + cfg.Code
	}
	runner := dashboardNewRunner(bin)
	handler := dashserver.Handler(cfg, runner, dashboardPage(), dashboardAssets())
	addr := net.JoinHostPort(bind, strconv.Itoa(port))
	runCtx, stop := dashboardContext()
	defer stop()
	if cfg.Code != "" {
		go tickWhile(runCtx, runner, constants.DASHBOARD_TICK_INTERVAL)
	}
	onListen := func(a net.Addr) {
		boundPort := port
		if ta, ok := a.(*net.TCPAddr); ok {
			boundPort = ta.Port
		}
		url := fmt.Sprintf("http://%s:%d/", constants.DASHBOARD_WANT_HOST_PREFIX, boundPort)
		birth, _ := dashproc.Birth(myPid)
		_ = dashproc.SaveUnlessLive(statePath, types.DashboardState{PID: myPid, Port: boundPort, URL: url, Build: dashCurrentBuild(), Birth: birth, Actions: *actions})
		url += fragment
		if *asJSON {
			printJSON(io, map[string]any{"url": url, "port": boundPort})
		} else {
			fmt.Fprintln(io.Out, url)
		}
		if *open {
			dashboardOpen(url, io)
		}
	}
	if err := dashboardServe(runCtx, addr, handler, onListen); err != nil {
		if dashAddrInUse(err) {
			return ExitError, fmt.Errorf(constants.DASHBOARD_ERR_PORT_IN_USE_FMT, port)
		}
		return ExitError, err
	}
	return ExitOK, nil
}

func dashAddrInUse(err error) bool {
	var op *net.OpError
	if errors.As(err, &op) {
		return errors.Is(op.Err, syscall.EADDRINUSE)
	}
	return errors.Is(err, syscall.EADDRINUSE)
}

func dashOpenBrowser(url string, io IO) {
	name := "xdg-open"
	if dashboardGOOS == "darwin" {
		name = "open"
	}
	cmd := exec.Command(name, url)
	if err := cmd.Start(); err != nil {
		fmt.Fprintln(io.Err, constants.DASHBOARD_ERR_OPEN_BROWSER)
	}
}
