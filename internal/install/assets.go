package install

import (
	"embed"
	"io/fs"
)

//go:embed all:assets
var assetFS embed.FS

//go:embed assets/codex.rules
var codexRules []byte

func skillFiles() (map[string][]byte, error) {
	out := map[string][]byte{}
	err := fs.WalkDir(assetFS, "assets/skills", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := assetFS.ReadFile(p)
		out[p[len("assets/skills/"):]] = b
		return err
	})
	return out, err
}
