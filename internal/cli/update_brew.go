package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"acp/internal/constants"
)

var brewPrefixes = constants.BREW_PREFIXES

var brewRun = func(bin string, io IO, args ...string) error {
	cmd := exec.Command(bin, args...)
	cmd.Stdout, cmd.Stderr = io.Err, io.Err
	return cmd.Run()
}

func brewPrefix() string {
	for _, p := range brewPrefixes {
		if _, err := os.Stat(filepath.Join(p, "Cellar", "acp")); err == nil {
			return p
		}
	}
	return ""
}

func updateWithBrew(prefix string, asJSON bool, io IO) (int, error) {
	brew := filepath.Join(prefix, "bin", "brew")
	for _, args := range [][]string{{"update"}, {"upgrade", constants.BREW_FORMULA}} {
		if err := brewRun(brew, io, args...); err != nil {
			return ExitError, fmt.Errorf("brew %s: %w", args[0], err)
		}
	}
	if installedBySetup(io) {
		if err := updateRunSetup(filepath.Join(prefix, "bin", "acp"), asJSON, io); err != nil {
			fmt.Fprintf(io.Err, constants.UPDATE_WARN_SETUP_FMT+"\n", err)
		}
	}
	if asJSON {
		printJSON(io, map[string]any{"manager": "homebrew"})
		return ExitOK, nil
	}
	fmt.Fprintln(io.Out, constants.BREW_DONE_MSG)
	return ExitOK, nil
}
