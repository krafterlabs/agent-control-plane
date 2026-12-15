package archtest

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypesAndConstantsLiveInTheirOwnFiles(t *testing.T) {
	root := repoRoot(t)
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if n := d.Name(); n == ".git" || n == "testdata" || n == "bin" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || generated(path) {
			return nil
		}
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return err
		}
		if f.Name.Name == "main" {
			return nil
		}
		base, rel := filepath.Base(path), ""
		rel, _ = filepath.Rel(root, path)
		for _, decl := range f.Decls {
			g, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			line := fset.Position(g.Pos()).Line
			switch {
			case g.Tok == token.TYPE && base != "types.go":
				t.Errorf("%s:%d: type declarations belong in types.go", rel, line)
			case g.Tok == token.CONST && base != "consts.go":
				t.Errorf("%s:%d: constants belong in consts.go", rel, line)
			case g.Tok == token.VAR && isSentinelErrors(g) && base != "consts.go":
				t.Errorf("%s:%d: sentinel errors belong in consts.go", rel, line)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func isSentinelErrors(g *ast.GenDecl) bool {
	for _, s := range g.Specs {
		v, ok := s.(*ast.ValueSpec)
		if !ok || len(v.Values) == 0 {
			return false
		}
		for _, val := range v.Values {
			c, ok := val.(*ast.CallExpr)
			if !ok {
				return false
			}
			sel, ok := c.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "New" {
				return false
			}
			if id, ok := sel.X.(*ast.Ident); !ok || id.Name != "errors" {
				return false
			}
		}
	}
	return true
}
