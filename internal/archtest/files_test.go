package archtest

import (
	"go/ast"
	"go/token"
	"path"
	"testing"
)

func TestTypesAndConstantsLiveInTheirOwnFiles(t *testing.T) {
	for _, g := range goFiles(t) {
		if g.test || g.ast.Name.Name == "main" || checkedDir(t, g.dir) {
			continue
		}
		base := path.Base(g.rel)
		for _, decl := range g.ast.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			line := g.line(gd.Pos())
			switch {
			case gd.Tok == token.TYPE && base != "types.go":
				t.Errorf("%s:%d: type declarations belong in types.go", g.rel, line)
			case gd.Tok == token.CONST && base != "consts.go":
				t.Errorf("%s:%d: constants belong in consts.go", g.rel, line)
			case gd.Tok == token.VAR && isSentinelErrors(gd) && base != "consts.go":
				t.Errorf("%s:%d: sentinel errors belong in consts.go", g.rel, line)
			}
		}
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
