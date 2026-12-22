package dashserver

import (
	"context"
	"fmt"
	"io"
	"slices"
	"time"

	"acp/internal/constants"
	"acp/internal/types"
)

func newWatchHub(run types.Runner, restartDelay time.Duration) *watchHub {
	return &watchHub{run: run, restartDelay: restartDelay, tabs: map[chan string]bool{}}
}

func (h *watchHub) subscribe() (chan string, []string, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	tab := make(chan string, constants.DASHBOARD_HUB_TAB_BUFFER)
	if h.cancel == nil {
		ctx, cancel := context.WithCancel(context.Background())
		reader, err := h.watch(ctx)
		if err != nil {
			cancel()
			return nil, nil, err
		}
		h.cancel, h.done, h.backlog = cancel, make(chan struct{}), nil
		go h.pump(ctx, reader, h.done)
	}
	h.tabs[tab] = true
	return tab, slices.Clone(h.backlog), nil
}

func (h *watchHub) unsubscribe(tab chan string) {
	h.mu.Lock()
	delete(h.tabs, tab)
	cancel, done := h.cancel, h.done
	if len(h.tabs) > 0 || cancel == nil {
		h.mu.Unlock()
		return
	}
	h.cancel = nil
	cancel()
	h.mu.Unlock()
	<-done
}

func (h *watchHub) watch(ctx context.Context) (io.ReadCloser, error) {
	return h.run.Stream(ctx, constants.DASHBOARD_CMD_WATCH, constants.DASHBOARD_FLAG_JSON, constants.DASHBOARD_FLAG_FOLLOW)
}

func (h *watchHub) pump(ctx context.Context, reader io.ReadCloser, done chan struct{}) {
	defer close(done)
	for {
		err := h.relay(ctx, reader)
		_ = reader.Close()
		if err != nil {
			h.comment(ctx, err)
		}
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(h.restartDelay):
			}
			if reader, err = h.watch(ctx); err == nil {
				break
			}
			h.comment(ctx, err)
		}
	}
}

func (h *watchHub) relay(ctx context.Context, reader io.Reader) error {
	lines, errc := dashScan(ctx, reader)
	send := func(line string) { h.broadcast(ctx, fmt.Sprintf("data: %s\n\n", line), true) }
	for {
		select {
		case <-ctx.Done():
			return nil
		case line := <-lines:
			send(line)
		case err := <-errc:
			for {
				select {
				case line := <-lines:
					send(line)
				default:
					return err
				}
			}
		}
	}
}

func (h *watchHub) comment(ctx context.Context, err error) {
	h.broadcast(ctx, fmt.Sprintf(": error %s\n\n", dashFirstLine(err.Error())), false)
}

func (h *watchHub) broadcast(ctx context.Context, frame string, keep bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ctx.Err() != nil {
		return
	}
	if keep {
		h.backlog = append(h.backlog, frame)
		h.backlog = h.backlog[max(0, len(h.backlog)-constants.DASHBOARD_HUB_BACKLOG):]
	}
	for tab := range h.tabs {
		select {
		case tab <- frame:
		default:
			close(tab)
			delete(h.tabs, tab)
		}
	}
}
