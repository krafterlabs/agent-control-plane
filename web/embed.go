package web

import (
	"embed"
	"io/fs"
)

//go:embed dist
var DistFS embed.FS

func Index() []byte {
	b, err := fs.ReadFile(DistFS, "dist/index.html")
	if err != nil {
		panic(err)
	}
	return b
}

func Assets() fs.FS {
	sub, err := fs.Sub(DistFS, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
