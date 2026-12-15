package tmux

type Host struct {
	Socket string

	Bin string
}

type execError struct {
	args   []string
	stderr string
	err    error
}
