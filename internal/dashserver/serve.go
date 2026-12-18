package dashserver

import (
	"context"
	"net"
	"net/http"

	"acp/internal/constants"
)

func Serve(ctx context.Context, addr string, h http.Handler, onListen func(net.Addr)) error {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	if onListen != nil {
		onListen(ln.Addr())
	}
	srv := &http.Server{
		Handler:           h,
		ReadHeaderTimeout: constants.DASHBOARD_SERVE_READ_HEADER_TIMEOUT,
		BaseContext: func(net.Listener) context.Context {
			return ctx
		},
	}
	errc := make(chan error, 1)
	go func() {
		errc <- srv.Serve(ln)
	}()
	select {
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), constants.DASHBOARD_SERVE_SHUTDOWN_TIMEOUT)
		defer cancel()
		_ = srv.Shutdown(shutdown)
		<-errc
		return nil
	case err := <-errc:
		if err == http.ErrServerClosed {
			return nil
		}
		return err
	}
}
