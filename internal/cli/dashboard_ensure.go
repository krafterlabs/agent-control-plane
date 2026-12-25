package cli

import (
	"fmt"

	"acp/internal/constants"
	"acp/internal/dashproc"
)

func dashEnsure(port int, portSet, open, asJSON bool, io IO) (int, error) {
	statePath, err := dashStateFilePath(io.Getenv)
	if err != nil {
		return ExitError, err
	}
	st, started, err := dashproc.Ensure(statePath, dashCurrentBuild(), port, portSet, dashboardExecutable)
	if err != nil {
		return ExitError, err
	}
	return dashEnsurePrint(st.URL, st.Port, started, open, asJSON, io)
}

func dashStopRecorded(io IO) (int, error) {
	statePath, err := dashStateFilePath(io.Getenv)
	if err != nil {
		return ExitError, err
	}
	stopped, err := dashproc.Stop(statePath)
	if err != nil {
		return ExitError, err
	}
	if stopped {
		fmt.Fprintln(io.Out, constants.DASHBOARD_STOPPED)
	}
	return ExitOK, nil
}

func dashRestartAfterSetup(bin string, replaced, asJSON bool, io IO) {
	statePath, err := dashStateFilePath(io.Getenv)
	if err != nil {
		return
	}
	url, err := dashproc.Restart(statePath, dashCurrentBuild(), bin, replaced)
	if err != nil {
		fmt.Fprintf(io.Err, constants.DASHBOARD_WARN_RESTART_FMT+"\n", err)
		return
	}
	if url != "" && !asJSON {
		fmt.Fprintf(io.Out, constants.DASHBOARD_RESTARTED_FMT+"\n", url)
	}
}

func dashEnsurePrint(url string, port int, started, open, asJSON bool, io IO) (int, error) {
	if asJSON {
		printJSON(io, map[string]any{"url": url, "port": port, "started": started})
	} else {
		fmt.Fprintln(io.Out, url)
	}
	if open {
		dashboardOpen(url, io)
	}
	return ExitOK, nil
}
