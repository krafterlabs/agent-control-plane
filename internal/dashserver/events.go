package dashserver

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
)

func serveEvents(w http.ResponseWriter, r *http.Request, run types.Runner, pingEvery time.Duration) {
	serveEventsWithRestart(w, r, run, pingEvery, constants.DASHBOARD_RESTART_DELAY)
}

func serveEventsWithRestart(w http.ResponseWriter, r *http.Request, run types.Runner, pingEvery, restartDelay time.Duration) {
	reader, err := run.Stream(r.Context(), constants.DASHBOARD_CMD_WATCH, constants.DASHBOARD_FLAG_JSON, constants.DASHBOARD_FLAG_FOLLOW)
	if err != nil {
		dashWriteJSONError(w, http.StatusBadGateway, err.Error(), 0)
		return
	}

	w.Header().Set("Content-Type", constants.DASHBOARD_CONTENT_TYPE_SSE)
	w.Header().Set("Cache-Control", constants.DASHBOARD_CACHE_CONTROL_NO_STORE)
	w.WriteHeader(http.StatusOK)

	fl, _ := w.(http.Flusher)
	tick := time.NewTicker(pingEvery)
	defer tick.Stop()

	for {
		scanErr := relayEventStream(w, r, reader, tick, fl)
		_ = reader.Close()
		if r.Context().Err() != nil {
			return
		}
		if scanErr != nil {
			dashWriteSSEComment(w, fl, scanErr.Error())
		}
		for {
			if !waitRestart(w, r, restartDelay, tick, fl) {
				return
			}
			reader, err = run.Stream(r.Context(), constants.DASHBOARD_CMD_WATCH, constants.DASHBOARD_FLAG_JSON, constants.DASHBOARD_FLAG_FOLLOW)
			if err == nil {
				break
			}
			dashWriteSSEComment(w, fl, dashFirstLine(err.Error()))
		}
	}
}

func relayEventStream(w http.ResponseWriter, r *http.Request, reader io.Reader, tick *time.Ticker, fl http.Flusher) error {
	lines := make(chan string, 1)
	errc := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(reader)
		sc.Buffer(make([]byte, 0, 64*1024), constants.DASHBOARD_SSE_SCANNER_MAX)
		for sc.Scan() {
			select {
			case <-r.Context().Done():
				return
			case lines <- sc.Text():
			}
		}
		select {
		case <-r.Context().Done():
		case errc <- sc.Err():
		}
	}()
	for {
		select {
		case <-r.Context().Done():
			return r.Context().Err()
		case line := <-lines:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", line)
			if fl != nil {
				fl.Flush()
			}
		case err := <-errc:
			for {
				select {
				case line := <-lines:
					_, _ = fmt.Fprintf(w, "data: %s\n\n", line)
					if fl != nil {
						fl.Flush()
					}
				default:
					return err
				}
			}
		case <-tick.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			if fl != nil {
				fl.Flush()
			}
		}
	}
}

func waitRestart(w http.ResponseWriter, r *http.Request, delay time.Duration, tick *time.Ticker, fl http.Flusher) bool {
	deadline := time.NewTimer(delay)
	defer deadline.Stop()
	for {
		select {
		case <-r.Context().Done():
			return false
		case <-deadline.C:
			return true
		case <-tick.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			if fl != nil {
				fl.Flush()
			}
		}
	}
}

func dashWriteSSEComment(w http.ResponseWriter, fl http.Flusher, msg string) {
	_, _ = fmt.Fprintf(w, ": error %s\n\n", dashFirstLine(msg))
	if fl != nil {
		fl.Flush()
	}
}
