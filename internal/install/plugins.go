package install

import (
	"io/fs"
	"strings"
)

func pluginFiles() (map[string][]byte, error) {
	out := map[string][]byte{}
	err := fs.WalkDir(assetFS, "assets/claude-plugins", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.Contains(p, ".test.") {
			return err
		}
		b, err := assetFS.ReadFile(p)
		out[p[len("assets/claude-plugins/"):]] = b
		return err
	})
	return out, err
}
