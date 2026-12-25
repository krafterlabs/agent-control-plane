package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"acp/internal/app"
	"acp/internal/constants"
	"acp/internal/utils"
)

var completionTTY = isTerminal

func installCompletion(shell, script, goos string, getenv func(string) string, out io.Writer) error {
	target, err := completionTarget(shell, goos, getenv, func(p string) bool {
		_, err := os.Lstat(p)
		return err == nil
	})
	if err != nil {
		return err
	}
	file := target
	if shell != "fish" {
		paths, err := app.ResolvePaths(getenv)
		if err != nil {
			return err
		}
		file = filepath.Join(paths.State, constants.COMPLETION_DIR, constants.COMPLETION_FILE_PREFIX+shell)
	}
	var rc, merged string
	var rcChanged bool
	if shell != "fish" {
		old, err := os.ReadFile(target)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("read %s: %w", target, err)
		}
		rc = string(old)
		if merged, err = mergeCompletionBlock(rc, completionBlock(shell, file)); err != nil {
			return fmt.Errorf("%s: %w", target, err)
		}
		rcChanged = merged != rc
	}
	fileChanged, err := writeCompletionFile(shell, file, constants.COMPLETION_FILE_HEADER+script)
	if err != nil {
		return err
	}
	if fileChanged {
		fmt.Fprintf(out, "wrote %s\n", utils.Safe(file))
	}
	if rcChanged {
		if err := utils.WriteThrough(target, []byte(merged), 0o644); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
		fmt.Fprintf(out, "added the acp completion block to %s\n", utils.Safe(target))
	}
	if !fileChanged && !rcChanged {
		fmt.Fprintf(out, "%s completion is already installed (%s)\n", shell, utils.Safe(file))
	}
	activate := "exec " + shell
	if shell == "bash" && goos == "darwin" {
		activate += " -l"
	}
	fmt.Fprintf(out, "To activate it in this terminal now, run: %s\n", activate)
	return nil
}

func completionTarget(shell, goos string, getenv func(string) string, exists func(string) bool) (string, error) {
	home := getenv(constants.ENV_HOME)
	if !filepath.IsAbs(home) {
		return "", fmt.Errorf("%s is not set to an absolute path; use --print and install the script by hand", constants.ENV_HOME)
	}
	switch shell {
	case "zsh":
		if z := getenv(constants.ENV_ZDOTDIR); filepath.IsAbs(z) {
			home = z
		}
		return filepath.Join(home, ".zshrc"), nil
	case "fish":
		base := getenv(constants.ENV_XDG_CONFIG_HOME)
		if !filepath.IsAbs(base) {
			base = filepath.Join(home, ".config")
		}
		return filepath.Join(base, "fish", "completions", "acp.fish"), nil
	}
	if goos != "darwin" {
		return filepath.Join(home, ".bashrc"), nil
	}
	for _, name := range []string{".bash_profile", ".bash_login", ".profile"} {
		if p := filepath.Join(home, name); exists(p) {
			return p, nil
		}
	}
	return filepath.Join(home, ".bash_profile"), nil
}

func mergeCompletionBlock(old, block string) (string, error) {
	lines := strings.SplitAfter(old, "\n")
	start, pos := -1, 0
	for _, line := range lines {
		switch strings.TrimSuffix(line, "\n") {
		case constants.COMPLETION_BLOCK_BEGIN:
			if start < 0 {
				start = pos
			}
		case constants.COMPLETION_BLOCK_END:
			if start >= 0 {
				return old[:start] + block + old[pos+len(line):], nil
			}
		}
		pos += len(line)
	}
	if start >= 0 {
		return "", fmt.Errorf("found %q without %q; fix or remove that block, then run this again", constants.COMPLETION_BLOCK_BEGIN, constants.COMPLETION_BLOCK_END)
	}
	if old != "" && !strings.HasSuffix(old, "\n") {
		old += "\n"
	}
	return old + block, nil
}

func completionBlock(shell, file string) string {
	q := "'" + strings.ReplaceAll(file, "'", `'\''`) + "'"
	body := "if [ -n \"${BASH_VERSION:-}\" ] && [ -r " + q + " ]; then . " + q + "; fi\n"
	if shell == "zsh" {
		body = "if [[ -r " + q + " ]]; then\n  (( $+functions[compdef] )) || { autoload -Uz compinit && compinit }\n  source " + q + "\nfi\n"
	}
	return constants.COMPLETION_BLOCK_BEGIN + "\n" + body + constants.COMPLETION_BLOCK_END + "\n"
}

func writeCompletionFile(shell, path, content string) (bool, error) {
	old, err := os.ReadFile(path)
	switch {
	case err == nil && string(old) == content:
		return false, nil
	case err == nil && shell == "fish" && !strings.HasPrefix(string(old), constants.COMPLETION_FILE_HEADER):
		return false, fmt.Errorf("%s exists and was not written by acp; move it away, or use --print", path)
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	mode := os.FileMode(0o700)
	if shell == "fish" {
		mode = 0o755
	}
	if err := os.MkdirAll(filepath.Dir(path), mode); err != nil {
		return false, fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		return false, fmt.Errorf("write %s: %w", path, err)
	}
	return true, nil
}
