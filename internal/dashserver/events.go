package dashserver

import (
	"bufio"
	"fmt"
	"net/http"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
)

func serveEvents(w http.ResponseWriter, r *http.Request, run types.Runner, pingEvery time.Duration) {
	reader, err := run.Stream(r.Context(), constants.DASHBOARD_CMD_WATCH, constants.DASHBOARD_FLAG_JSON)
	if err != nil {
		dashWriteJSONError(w, http.StatusBadGateway, err.Error(), 0)
		return
	}
	defer reader.Close()

	w.Header().Set("Content-Type", constants.DASHBOARD_CONTENT_TYPE_SSE)
	w.Header().Set("Cache-Control", constants.DASHBOARD_CACHE_CONTROL_NO_STORE)
	w.WriteHeader(http.StatusOK)

	fl, _ := w.(http.Flusher)
	tick := time.NewTicker(pingEvery)
	defer tick.Stop()
	lines := make(chan string, 1)
	errc := make(chan error, 1)
	go func() {
		sc := bufio.NewScanner(reader)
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
			return
		case line := <-lines:
			_, _ = fmt.Fprintf(w, "data: %s\n\n", line)
			if fl != nil {
				fl.Flush()
			}
		case err := <-errc:
			if err != nil {
				return
			}
			return
		case <-tick.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			if fl != nil {
				fl.Flush()
			}
		}
	}
}
