package cli

import (
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"acp/internal/constants"
)

func TestCompletionRCPath(t *testing.T) {
	tests := []struct {
		name, shell, goos string
		env               map[string]string
		have              []string
		want              string
	}{
		{"zsh", "zsh", "linux", nil, nil, "/h/.zshrc"},
		{"zsh zdotdir", "zsh", "darwin", map[string]string{"ZDOTDIR": "/z"}, nil, "/z/.zshrc"},
		{"zsh relative zdotdir", "zsh", "darwin", map[string]string{"ZDOTDIR": "z"}, nil, "/h/.zshrc"},
		{"bash linux", "bash", "linux", nil, []string{"/h/.bash_profile"}, "/h/.bashrc"},
		{"bash mac none", "bash", "darwin", nil, nil, "/h/.bash_profile"},
		{"bash mac profile only", "bash", "darwin", nil, []string{"/h/.profile"}, "/h/.profile"},
		{"bash mac login first", "bash", "darwin", nil, []string{"/h/.profile", "/h/.bash_login"}, "/h/.bash_login"},
		{"bash mac bash_profile first", "bash", "darwin", nil, []string{"/h/.profile", "/h/.bash_profile"}, "/h/.bash_profile"},
		{"fish", "fish", "linux", nil, nil, "/h/.config/fish/completions/acp.fish"},
		{"fish xdg", "fish", "linux", map[string]string{"XDG_CONFIG_HOME": "/x"}, nil, "/x/fish/completions/acp.fish"},
		{"fish relative xdg", "fish", "linux", map[string]string{"XDG_CONFIG_HOME": "x"}, nil, "/h/.config/fish/completions/acp.fish"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(k string) string {
				if k == "HOME" {
					return "/h"
				}
				return tt.env[k]
			}
			has := func(p string) bool {
				for _, h := range tt.have {
					if h == p {
						return true
					}
				}
				return false
			}
			got, err := completionTarget(tt.shell, tt.goos, getenv, has)
			if err != nil || got != tt.want {
				t.Fatalf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
	if _, err := completionTarget("zsh", "linux", func(string) string { return "" }, func(string) bool { return false }); err == nil {
		t.Fatal("missing HOME was accepted")
	}
}

func TestCompletionMergeBlock(t *testing.T) {
	block := constants.COMPLETION_BLOCK_BEGIN + "\nnew\n" + constants.COMPLETION_BLOCK_END + "\n"
	old := constants.COMPLETION_BLOCK_BEGIN + "\nold\n" + constants.COMPLETION_BLOCK_END + "\n"
	tests := []struct {
		name, in, want string
		bad            bool
	}{
		{"empty", "", block, false},
		{"append", "a\r\n\tb  \n", "a\r\n\tb  \n" + block, false},
		{"no final newline", "a", "a\n" + block, false},
		{"present", "a\n" + block + "z", "a\n" + block + "z", false},
		{"replace in place", "a\n" + old + "z", "a\n" + block + "z", false},
		{"unterminated", "a\n" + constants.COMPLETION_BLOCK_BEGIN + "\nz\n", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := mergeCompletionBlock(tt.in, block)
			if (err != nil) != tt.bad || got != tt.want {
				t.Fatalf("got %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}

func completionTerminal(t *testing.T) *harness {
	t.Helper()
	old := completionTTY
	completionTTY = func(io.Writer) bool { return true }
	t.Cleanup(func() { completionTTY = old })
	h := newHarness(t)
	h.env["HOME"] = t.TempDir()
	h.env["ACP_HOME"] = filepath.Join(h.env["HOME"], "acp home's")
	return h
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestCompletionInstallIsIdempotent(t *testing.T) {
	for _, shell := range []string{"zsh", "bash", "fish"} {
		t.Run(shell, func(t *testing.T) {
			h := completionTerminal(t)
			code, out, errs := h.run("completion", shell)
			if code != ExitOK || errs != "" || !strings.Contains(out, "exec "+shell) {
				t.Fatalf("%d %q %q", code, out, errs)
			}
			target, err := completionTarget(shell, "linux", func(k string) string { return h.env[k] }, func(string) bool { return false })
			if err != nil {
				t.Fatal(err)
			}
			if shell == "bash" {
				matches, _ := filepath.Glob(filepath.Join(h.env["HOME"], ".bash*"))
				if len(matches) != 1 {
					t.Fatalf("bash rc files: %v", matches)
				}
				target = matches[0]
			}
			files := []string{target}
			if shell != "fish" {
				files = append(files, filepath.Join(h.env["ACP_HOME"], "completions", "acp."+shell))
			}
			past := time.Now().Add(-time.Hour).Truncate(time.Second)
			before := map[string]string{}
			for _, f := range files {
				before[f] = readFile(t, f)
				if !strings.Contains(out, f) {
					t.Errorf("output does not name %s: %q", f, out)
				}
				if err := os.Chtimes(f, past, past); err != nil {
					t.Fatal(err)
				}
			}
			code, out, errs = h.run("completion", shell)
			if code != ExitOK || errs != "" || !strings.Contains(out, "already installed") {
				t.Fatalf("second run: %d %q %q", code, out, errs)
			}
			for _, f := range files {
				fi, err := os.Stat(f)
				if err != nil || !fi.ModTime().Equal(past) || readFile(t, f) != before[f] {
					t.Errorf("second run touched %s", f)
				}
			}
		})
	}
}

func TestCompletionInstallWritesThroughSymlink(t *testing.T) {
	h := completionTerminal(t)
	home := h.env["HOME"]
	real := filepath.Join(home, "dotfiles-zshrc")
	const BEFORE = "export A=1\n# mine\n"
	if err := os.WriteFile(real, []byte(BEFORE), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(home, ".zshrc")
	if err := os.Symlink(real, link); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := h.run("completion", "zsh"); code != ExitOK {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("rc is no longer a symlink: %v", err)
	}
	got := readFile(t, real)
	if !strings.HasPrefix(got, BEFORE+constants.COMPLETION_BLOCK_BEGIN+"\n") {
		t.Fatalf("target = %q", got)
	}
	if fi, _ := os.Stat(real); fi.Mode().Perm() != 0o600 {
		t.Fatalf("mode = %v", fi.Mode())
	}
}

func TestCompletionPrints(t *testing.T) {
	h := completionTerminal(t)
	code, out, errs := h.run("completion", "--print", "zsh")
	if code != ExitOK || errs != "" || !strings.HasPrefix(out, "#compdef acp\n") {
		t.Fatalf("--print: %d %q %q", code, out, errs)
	}
	completionTTY = func(io.Writer) bool { return false }
	code, piped, errs := h.run("completion", "zsh")
	if code != ExitOK || errs != "" || piped != out {
		t.Fatalf("pipe: %d %q %q", code, piped, errs)
	}
	entries, err := os.ReadDir(h.env["HOME"])
	if err != nil || len(entries) != 0 {
		t.Fatalf("printing wrote files: %v %v", entries, err)
	}
}

func TestCompletionInstallKeepsForeignFishFile(t *testing.T) {
	h := completionTerminal(t)
	p := filepath.Join(h.env["HOME"], ".config", "fish", "completions", "acp.fish")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errs := h.run("completion", "fish")
	if code != ExitError || !strings.Contains(errs, "not written by acp") || readFile(t, p) != "mine\n" {
		t.Fatalf("%d %q", code, errs)
	}
}

func TestCompletionInstallDoesNotCreateNewHomeBeforeMigration(t *testing.T) {
	h := completionTerminal(t)
	home := h.env["HOME"]
	delete(h.env, "ACP_HOME")
	legacy := filepath.Join(home, ".local", "state", "acp")
	if err := os.MkdirAll(legacy, 0o700); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := h.run("completion", "zsh"); code != ExitOK {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if _, err := os.Lstat(filepath.Join(home, ".acp")); !os.IsNotExist(err) {
		t.Fatalf("~/.acp was created, which would hide the old ledger: %v", err)
	}
	readFile(t, filepath.Join(legacy, "completions", "acp.zsh"))
}

func TestCompletionZshBlockLoadsWithAndWithoutCompinit(t *testing.T) {
	zsh, err := exec.LookPath("zsh")
	if err != nil {
		t.Skip("zsh not installed")
	}
	for name, rc := range map[string]string{"without": "", "with": "autoload -Uz compinit && compinit -u\n"} {
		t.Run(name, func(t *testing.T) {
			h := completionTerminal(t)
			home := h.env["HOME"]
			if err := os.WriteFile(filepath.Join(home, ".zshrc"), []byte(rc), 0o644); err != nil {
				t.Fatal(err)
			}
			if code, out, errs := h.run("completion", "zsh"); code != ExitOK {
				t.Fatalf("%d %q %q", code, out, errs)
			}
			cmd := exec.Command(zsh, "-f", "-c", `source "$HOME/.zshrc"; print -r -- "registered=$_comps[acp]"`)
			cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
			cmd.Stdin = strings.NewReader("y\n")
			got, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(got), "registered=_acp") {
				t.Fatalf("%v: %s", err, got)
			}
		})
	}
}

func TestCompletionInstallReplacesTheRCFileInsteadOfRewritingIt(t *testing.T) {
	h := completionTerminal(t)
	home := h.env["HOME"]
	rc := filepath.Join(home, ".zshrc")
	const BEFORE = "export A=1\n"
	if err := os.WriteFile(rc, []byte(BEFORE), 0o640); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(rc, 0o640); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(home, "old")
	if err := os.Link(rc, old); err != nil {
		t.Fatal(err)
	}
	if code, out, errs := h.run("completion", "zsh"); code != ExitOK {
		t.Fatalf("%d %q %q", code, out, errs)
	}
	if got := readFile(t, old); got != BEFORE {
		t.Fatalf("the rc file was rewritten in place: %q", got)
	}
	if fi, err := os.Stat(rc); err != nil || fi.Mode().Perm() != 0o640 {
		t.Fatalf("mode = %v %v", fi.Mode(), err)
	}
}
