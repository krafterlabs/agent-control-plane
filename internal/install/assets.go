package install

import (
	"embed"
	"io/fs"
	"sort"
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

func sortedKeys[V any](m map[string]V) []string {
	k := make([]string, 0, len(m))
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}
