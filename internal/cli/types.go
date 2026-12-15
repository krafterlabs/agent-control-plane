package cli

import (
	"acp/internal/app"
	"acp/internal/session"
	"io"
)

type IO struct {
	Out, Err io.Writer
	In       io.Reader
	Getenv   func(string) string
	Pid      int
	Proc     session.Proc
}

type usageError struct{ msg string }

type check struct {
	Name   string `json:"name"`
	OK     bool   `json:"ok"`
	Detail string `json:"detail"`
}

type scoreFlags []string

type dashSource struct{ a *app.App }

type helpEntry struct {
	Name    string
	Group   string
	Args    string
	Desc    string
	Usage   string
	Example string
}
