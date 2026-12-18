package cli

import (
	"encoding/json"
	"fmt"
)

func wantsJSON(args []string) bool {
	for _, a := range args {
		if a == "--" {
			break
		}
		if a == "--json" || a == "-json" {
			return true
		}
	}
	return false
}

func errorJSON(cmd, message string, exitCode int, kind string) ([]byte, error) {
	return json.Marshal(struct {
		Error    string `json:"error"`
		ExitCode int    `json:"exit_code"`
		Command  string `json:"command"`
		Kind     string `json:"kind"`
	}{Error: message, ExitCode: exitCode, Command: cmd, Kind: kind})
}

func printErrorJSON(io IO, runArgs []string, cmd string, err error, exitCode int, kind string) {
	if !wantsJSON(runArgs) {
		return
	}
	line, encErr := errorJSON(cmd, err.Error(), exitCode, kind)
	if encErr != nil {
		return
	}
	fmt.Fprintf(io.Err, "%s\n", line)
}
