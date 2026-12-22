package types

type Theme struct {
	Dark    bool
	NoColor bool
}

type StateLabel struct {
	Word  string
	Token string
}

type ColorPair struct {
	Dark  string
	Light string
}
