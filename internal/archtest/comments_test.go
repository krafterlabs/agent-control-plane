package archtest

import (
	"strings"
	"testing"
)

func TestCodeHasNoComments(t *testing.T) {
	for _, g := range goFiles(t) {
		for _, cg := range g.ast.Comments {
			for _, c := range cg.List {
				if !strings.HasPrefix(c.Text, "//go:") && !strings.HasPrefix(c.Text, "//line ") {
					t.Errorf("%s:%d: comment; move the explanation to docs/", g.rel, g.line(c.Pos()))
				}
			}
		}
	}
}
