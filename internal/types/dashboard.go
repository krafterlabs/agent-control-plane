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
	Port  int
	Token string
	Bind  string
}
