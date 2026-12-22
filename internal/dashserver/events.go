package dashserver

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
)

func serveEvents(w http.ResponseWriter, r *http.Request, run types.Runner, pingEvery time.Duration) {
	serveHubEvents(w, r, newWatchHub(run, constants.DASHBOARD_RESTART_DELAY), pingEvery)
}

func serveHubEvents(w http.ResponseWriter, r *http.Request, hub *watchHub, pingEvery time.Duration) {
	tab, backlog, err := hub.subscribe()
	if err != nil {
		dashWriteJSONError(w, http.StatusBadGateway, err.Error(), 0)
		return
	}
	defer hub.unsubscribe(tab)

	w.Header().Set("Content-Type", constants.DASHBOARD_CONTENT_TYPE_SSE)
	w.Header().Set("Cache-Control", constants.DASHBOARD_CACHE_CONTROL_NO_STORE)
	w.WriteHeader(http.StatusOK)

	fl, _ := w.(http.Flusher)
	send := func(frame string) {
		_, _ = w.Write([]byte(frame))
		if fl != nil {
			fl.Flush()
		}
	}
	for _, frame := range backlog {
		send(frame)
	}
	tick := time.NewTicker(pingEvery)
	defer tick.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case frame, open := <-tab:
			if !open {
				return
			}
			send(frame)
		case <-tick.C:
			send(": ping\n\n")
		}
	}
}

func dashScan(ctx context.Context, reader io.Reader) (<-chan string, <-chan error) {
	lines := make(chan string, 1)
	errc := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(reader)
		sc.Buffer(make([]byte, 0, 64*1024), constants.DASHBOARD_SSE_SCANNER_MAX)
		for sc.Scan() {
			select {
			case <-ctx.Done():
				return
			case lines <- sc.Text():
			}
		}
		select {
		case <-ctx.Done():
		case errc <- sc.Err():
		}
	}()
	return lines, errc
}
