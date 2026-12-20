package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"acp/internal/constants"
)

func ptySock(t *testing.T) string {
	return fmt.Sprintf("acp-pty-%d-%s", os.Getpid(), strings.NewReplacer("/", "-", " ", "-").Replace(t.Name()))
}

func tmuxRun(t *testing.T, sock string, args ...string) string {
	t.Helper()
	cmd := exec.Command("tmux", append([]string{"-L", sock, "-f", "/dev/null"}, args...)...)
	cmd.Env = append(os.Environ(), "TMUX=")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("tmux %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func waitFor(t *testing.T, sock, want string) string {
	t.Helper()
	var last string
	for i := 0; i < 60; i++ {
		last = tmuxRun(t, sock, "capture-pane", "-p", "-t", "dash")
		if strings.Contains(last, want) {
			return last
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatalf("never saw %q:\n%s", want, last)
	return ""
}

func TestDashboardPTYCaptures(t *testing.T) {
	skipFrozenTUI(t)
	r := newRig(t)

	res := r.agent(`"$ACP_BIN" role orchestrator`,
		`"$ACP_BIN" launch implementer --name 'Update docs' --text one --paths 'x/**' --json`,
		`"$ACP_BIN" launch implementer --name 'Package build' --text two --paths 'x/y' --json`)
	if !strings.HasPrefix(res[1], "0") || !strings.HasPrefix(res[2], "3") {
		t.Fatalf("seed: %v", res)
	}
	capDir := os.Getenv("ACP_CAPTURE_DIR")
	for _, theme := range []struct{ name, env string }{{"dark", "ACP_THEME=dark"}, {"light", "ACP_THEME=light"}, {"nocolor", "NO_COLOR=1"}} {
		for _, sz := range [][2]int{{140, 40}, {100, 28}, {70, 20}, {40, 10}} {
			name := fmt.Sprintf("%dx%d_%s", sz[0], sz[1], theme.name)
			t.Run(name, func(t *testing.T) {
				sock := ptySock(t)
				t.Cleanup(func() { exec.Command("tmux", "-L", sock, "kill-server").Run() })
				envs := strings.Join(r.env, "\x00")
				_ = envs
				cmdline := fmt.Sprintf("env ACP_AGENT_SCAN=off ACP_HOME=%s ACP_TMUX_SOCKET=%s %s TERM=xterm-256color %s tui; echo EXIT=$?; sleep 30",
					r.home, r.sock(), theme.env, r.bin)
				tmuxRun(t, sock, "new-session", "-d", "-s", "dash", "-x", fmt.Sprint(sz[0]), "-y", fmt.Sprint(sz[1]), "sh", "-c", cmdline)
				waitFor(t, sock, "acp ")
				time.Sleep(300 * time.Millisecond)
				plain := tmuxRun(t, sock, "capture-pane", "-p", "-t", "dash")
				ansi := tmuxRun(t, sock, "capture-pane", "-p", "-e", "-t", "dash")
				if sz[1] >= 12 && (!strings.Contains(plain, "update-docs") || !strings.Contains(plain, "WAIT")) {
					t.Fatalf("expected seeded rows:\n%s", plain)
				}
				hasColor := strings.Contains(ansi, "\x1b[38") || strings.Contains(ansi, "\x1b[3")
				if theme.name == "nocolor" && hasColor {
					t.Fatalf("NO_COLOR output contains color escapes:\n%q", ansi)
				}
				if theme.name != "nocolor" && sz[1] >= 12 && !hasColor {
					t.Fatalf("expected color escapes for %s", theme.name)
				}
				if capDir != "" {
					os.MkdirAll(capDir, 0o755)
					os.WriteFile(filepath.Join(capDir, name+".txt"), []byte(expandTabs(plain)), 0o644)
					os.WriteFile(filepath.Join(capDir, name+".ansi"), []byte(ansi), 0o644)
				}

				tmuxRun(t, sock, "send-keys", "-t", "dash", "q")
				after := waitFor(t, sock, "EXIT=0")
				if alt := strings.TrimSpace(tmuxRun(t, sock, "display-message", "-p", "-t", "dash", "#{alternate_on}")); alt != "0" {
					t.Fatalf("alternate screen not left (alternate_on=%s):\n%s", alt, after)
				}
			})
		}
	}
}

func expandTabs(s string) string {
	var out []rune
	col := 0
	for _, r := range s {
		switch r {
		case '\n':
			out = append(out, r)
			col = 0
		case '\t':
			n := 8 - col%8
			for i := 0; i < n; i++ {
				out = append(out, ' ')
			}
			col += n
		default:
			out = append(out, r)
			col++
		}
	}
	return string(out)
}

func TestDashboardResizeAndRefresh(t *testing.T) {
	skipFrozenTUI(t)
	r := newRig(t)
	r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch implementer --name 'First task' --text one --paths 'a/**' --json`)
	sock := ptySock(t)
	t.Cleanup(func() { exec.Command("tmux", "-L", sock, "kill-server").Run() })
	cmdline := fmt.Sprintf("env ACP_AGENT_SCAN=off ACP_HOME=%s ACP_TMUX_SOCKET=%s NO_COLOR=1 TERM=xterm-256color %s tui; echo EXIT=$?; sleep 30", r.home, r.sock(), r.bin)
	tmuxRun(t, sock, "new-session", "-d", "-s", "dash", "-x", "140", "-y", "40", "sh", "-c", cmdline)
	waitFor(t, sock, "first-task")
	tmuxRun(t, sock, "send-keys", "-t", "dash", "Enter")
	waitFor(t, sock, "[Status]")
	tmuxRun(t, sock, "send-keys", "-t", "dash", "-H", "1b")
	time.Sleep(500 * time.Millisecond)

	r.agent(`"$ACP_BIN" role orchestrator`, `"$ACP_BIN" launch implementer --name 'Late arrival' --text two --paths 'b/**' --json`)
	waitFor(t, sock, "late-arrival")
	tmuxRun(t, sock, "send-keys", "-t", "dash", "Enter")
	waitFor(t, sock, "[Status]")

	for _, sz := range [][2]int{{100, 28}, {70, 20}, {40, 10}, {140, 40}} {
		tmuxRun(t, sock, "resize-window", "-t", "dash", "-x", fmt.Sprint(sz[0]), "-y", fmt.Sprint(sz[1]))
		time.Sleep(500 * time.Millisecond)

		got := strings.Split(strings.TrimRight(strings.ReplaceAll(tmuxRun(t, sock, "capture-pane", "-p", "-t", "dash"), "\t", " "), "\n"), "\n")
		if len(got) > sz[1] {
			t.Fatalf("%v: %d lines", sz, len(got))
		}
		for i, l := range got {
			if n := len([]rune(l)); n > sz[0] {
				t.Fatalf("%v line %d is %d cells wide: %q", sz, i, n, l)
			}
		}
		joined := strings.Join(got, "\n")
		switch {
		case sz[1] < 12 && strings.Contains(joined, "1 Agents"):
			t.Fatalf("%v should collapse to the tiny layout:\n%s", sz, joined)
		case sz[1] >= 12 && sz[0] >= 60 && !strings.Contains(joined, "[Status]"):
			t.Fatalf("%v should show the detail pane:\n%s", sz, joined)
		case !strings.Contains(joined, "acp ") && sz[1] < 12:
			t.Fatalf("%v lost the title:\n%s", sz, joined)
		}
	}
	tmuxRun(t, sock, "send-keys", "-t", "dash", "q")
	waitFor(t, sock, "EXIT=0")
}

func TestDashboardArrowKeysPTY(t *testing.T) {
	skipFrozenTUI(t)
	r := newRig(t)
	res := r.agent(`"$ACP_BIN" role orchestrator`,
		`"$ACP_BIN" launch implementer --name 'First task' --text one --paths 'a/**' --json`,
		`"$ACP_BIN" launch implementer --name 'Second task' --text two --paths 'b/**' --json`)
	if !strings.HasPrefix(res[1], "0") || !strings.HasPrefix(res[2], "0") {
		t.Fatalf("seed: %v", res)
	}
	for _, c := range []struct{ name, down, up string }{
		{"csi", "1b 5b 42", "1b 5b 41"},
		{"ss3", "1b 4f 42", "1b 4f 41"},
	} {
		t.Run(c.name, func(t *testing.T) {
			sock := ptySock(t)
			t.Cleanup(func() { exec.Command("tmux", "-L", sock, "kill-server").Run() })
			cmdline := fmt.Sprintf("env ACP_AGENT_SCAN=off ACP_HOME=%s ACP_TMUX_SOCKET=%s NO_COLOR=1 TERM=xterm-256color %s tui; echo EXIT=$?; sleep 30", r.home, r.sock(), r.bin)
			tmuxRun(t, sock, "new-session", "-d", "-s", "dash", "-x", "100", "-y", "28", "sh", "-c", cmdline)
			waitFor(t, sock, "second-task")
			selected := func() string {
				for _, l := range strings.Split(tmuxRun(t, sock, "capture-pane", "-p", "-t", "dash"), "\n") {
					if strings.Contains(l, "│>") {
						return l
					}
				}
				return ""
			}
			first := selected()
			tmuxRun(t, sock, append([]string{"send-keys", "-t", "dash", "-H"}, strings.Fields(c.down)...)...)
			time.Sleep(500 * time.Millisecond)
			moved := selected()
			if moved == first || moved == "" {
				t.Fatalf("down arrow did not move the selection: %q -> %q", first, moved)
			}
			tmuxRun(t, sock, append([]string{"send-keys", "-t", "dash", "-H"}, strings.Fields(c.up)...)...)
			time.Sleep(500 * time.Millisecond)
			if back := selected(); back != first {
				t.Fatalf("up arrow did not return: %q vs %q", back, first)
			}
			tmuxRun(t, sock, "send-keys", "-t", "dash", "q")
			waitFor(t, sock, "EXIT=0")
		})
	}
}

func TestDashboardArrowReachesQueuePTY(t *testing.T) {
	skipFrozenTUI(t)
	r := newRig(t)
	res := r.agent(`"$ACP_BIN" role orchestrator`,
		`"$ACP_BIN" launch implementer --name 'Agent row' --text one --paths 'x/**' --json`,
		`"$ACP_BIN" launch implementer --name 'Queue row' --text two --paths 'x/y' --json`)
	if !strings.HasPrefix(res[1], "0") || !strings.HasPrefix(res[2], "3") {
		t.Fatalf("seed: %v", res)
	}
	sock := ptySock(t)
	t.Cleanup(func() { exec.Command("tmux", "-L", sock, "kill-server").Run() })
	cmdline := fmt.Sprintf("env ACP_AGENT_SCAN=off ACP_HOME=%s ACP_TMUX_SOCKET=%s NO_COLOR=1 TERM=xterm-256color %s tui; echo EXIT=$?; sleep 30", r.home, r.sock(), r.bin)
	tmuxRun(t, sock, "new-session", "-d", "-s", "dash", "-x", "100", "-y", "28", "sh", "-c", cmdline)
	waitFor(t, sock, "queue-row")
	tmuxRun(t, sock, "send-keys", "-t", "dash", "-H", "1b", "5b", "42")
	selected := ""
	for i := 0; i < 30 && !strings.Contains(selected, "queue-row"); i++ {
		time.Sleep(100 * time.Millisecond)
		for _, l := range strings.Split(tmuxRun(t, sock, "capture-pane", "-p", "-t", "dash"), "\n") {
			if strings.Contains(l, "│>") {
				selected = l
			}
		}
	}
	if !strings.Contains(selected, "queue-row") || strings.Contains(selected, "agent-row") {
		t.Fatalf("down arrow did not reach the queued ticket: %q", selected)
	}
	tmuxRun(t, sock, "send-keys", "-t", "dash", "q")
	waitFor(t, sock, "EXIT=0")
}

func skipFrozenTUI(t *testing.T) {
	t.Helper()
	if os.Getenv(constants.ENV_ACP_TUI_TESTS) == "" {
		t.Skip("the TUI is frozen (ADR 0068); set ACP_TUI_TESTS=1 to run its tests")
	}
}
