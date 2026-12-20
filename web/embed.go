package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var DistFS embed.FS

//go:embed fallback.html
var FallbackPage []byte

func Index() []byte {
	return indexFrom(DistFS)
}

func Assets() fs.FS {
	sub, err := fs.Sub(DistFS, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}

func indexFrom(fsys fs.FS) []byte {
	b, err := fs.ReadFile(fsys, "dist/index.html")
	if err != nil {
		return FallbackPage
	}
	return b
}
