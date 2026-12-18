package web

import _ "embed"

//go:embed index.html
var IndexContent []byte

func Index() []byte {
	return IndexContent
}
