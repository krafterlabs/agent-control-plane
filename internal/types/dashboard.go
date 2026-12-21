package types

import (
	"context"
	"io"
)

type Runner interface {
	Run(ctx context.Context, args ...string) (stdout []byte, stderr string, code int, err error)
	Stream(ctx context.Context, args ...string) (io.ReadCloser, error)
}

type DashConfig struct {
	Port int
}

type DashboardState struct {
	PID   int    `json:"pid"`
	Port  int    `json:"port"`
	URL   string `json:"url"`
	Build string `json:"build,omitempty"`
	Birth string `json:"birth,omitempty"`
}
