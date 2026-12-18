package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/dashserver"
	"acp/internal/types"
	"acp/web"
)

var (
	dashboardServe      = dashserver.Serve
	dashboardNewRunner  = dashserver.NewExecRunner
	dashboardPage       = web.Index
	dashboardRand       = rand.Read
	dashboardExecutable = os.Executable
	dashboardOpen       = dashOpenBrowser
	dashboardGOOS       = runtime.GOOS
	dashboardContext    = func() (context.Context, context.CancelFunc) {
		return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	}
)

func cmdDashboard(ctx context.Context, args []string, io IO) (int, error) {
	fs := newFlags("dashboard", io)
	portFlag := fs.Int("port", -1, "TCP port (default from config)")
	listen := fs.String("listen", constants.DASHBOARD_DEFAULT_LISTEN, "bind address")
	open := fs.Bool("open", false, "open the URL in a browser")
	asJSON := fs.Bool("json", false, "JSON output")
	if err := parse(fs, io, args); err != nil {
		return ExitUsage, err
	}
	if fs.NArg() > 0 {
		return ExitUsage, usageError{constants.DASHBOARD_USAGE}
	}
	a, err := app.Open(ctx, io.Getenv, app.Options{NoCreate: true})
	if err != nil {
		return ExitError, err
	}
	defer a.Close()
	port := a.Rules.Dashboard.Port
	if *portFlag >= 0 {
		port = *portFlag
	}
	if port < 1 || port > 65535 {
		return ExitUsage, usageError{fmt.Sprintf(constants.DASHBOARD_ERR_PORT_RANGE_FMT, port)}
	}
	if !dashLoopback(*listen) {
		warn := strings.ReplaceAll(constants.DASHBOARD_WARN_NON_LOOPBACK, "ADDR", *listen)
		fmt.Fprintln(io.Err, warn)
	}
	token, err := dashNewToken()
	if err != nil {
		return ExitError, err
	}
	bin, err := dashboardExecutable()
	if err != nil {
		return ExitError, err
	}
	cfg := types.DashConfig{Port: port, Token: token, Bind: *listen}
	runner := dashboardNewRunner(bin)
	handler := dashserver.Handler(cfg, runner, dashboardPage())
	addr := net.JoinHostPort(*listen, strconv.Itoa(port))
	runCtx, stop := dashboardContext()
	defer stop()
	onListen := func(a net.Addr) {
		boundPort := port
		if ta, ok := a.(*net.TCPAddr); ok {
			boundPort = ta.Port
		}
		url := fmt.Sprintf("http://%s:%d/?t=%s", constants.DASHBOARD_WANT_HOST_PREFIX, boundPort, token)
		if *asJSON {
			printJSON(io, map[string]any{"url": url, "port": boundPort, "listen": *listen})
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

func dashNewToken() (string, error) {
	b := make([]byte, constants.DASHBOARD_TOKEN_BYTES)
	if _, err := dashboardRand(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func dashLoopback(host string) bool {
	if strings.EqualFold(host, constants.DASHBOARD_LOCALHOST) {
		return true
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	if v4 := ip.To4(); v4 != nil && v4[0] == 127 {
		return true
	}
	return false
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
