package cli

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestConfigCommands(t *testing.T) {
	h := newHarness(t)
	code, out, errs := h.run("config", "path")
	if code != ExitOK || errs != "" || !strings.HasSuffix(strings.TrimSpace(out), "config.yml") {
		t.Fatalf("path: %d %q %q", code, out, errs)
	}
	cfgPath := strings.TrimSpace(out)

	if code, out, _ := h.run("config", "validate"); code != ExitOK || !strings.Contains(out, "valid, generation") {
		t.Fatalf("validate existing: %d %q", code, out)
	}
	os.Remove(cfgPath)
	if code, out, _ := h.run("config", "validate"); code != ExitOK || !strings.Contains(out, "embedded defaults") {
		t.Fatalf("validate missing: %d %q", code, out)
	}
	if code, out, _ := h.run("config", "show"); code != ExitOK || !strings.Contains(out, "providers:") {
		t.Fatalf("show defaults: %d %q", code, out)
	}
	if code, out, _ := h.run("config", "show", "--effective", "--json"); code != ExitOK || !strings.Contains(out, `"providers"`) && !strings.Contains(out, `"Providers"`) {
		t.Fatalf("show effective json: %d %q", code, out)
	}
	if code, _, _ := h.run("config", "init"); code != ExitOK {
		t.Fatalf("init failed: %d", code)
	}
	if code, _, errs := h.run("config", "init"); code != ExitError || !strings.Contains(errs, "already exists") {
		t.Fatalf("second init must refuse: %d %q", code, errs)
	}
	if code, _, _ := h.run("config", "set", "retention_days", "30"); code != ExitOK {
		t.Fatalf("set failed: %d", code)
	}
	if code, _, errs := h.run("config", "set", "bogus", "1"); code != ExitError || !strings.Contains(errs, "invalid keys") {
		t.Fatalf("bad key must refuse: %d %q", code, errs)
	}
	b, err := os.ReadFile(cfgPath)
	if err != nil || !strings.Contains(string(b), "retention_days: 30") {
		t.Fatalf("config not updated: %v\n%s", err, b)
	}
	ed := filepath.Join(t.TempDir(), "ed.sh")
	os.WriteFile(ed, []byte("#!/bin/sh\nprintf 'version: 1\\nretention_days: 45\\n' >\"$1\"\n"), 0o755)
	atTerminal(t)
	h.env["EDITOR"] = ed
	if code, _, errs := h.run("config", "edit"); code != ExitOK {
		t.Fatalf("edit failed: %d %q", code, errs)
	}
	b, _ = os.ReadFile(cfgPath)
	if !strings.Contains(string(b), "retention_days: 45") {
		t.Fatalf("edit did not persist: %s", b)
	}
	os.WriteFile(ed, []byte("#!/bin/sh\nprintf 'version: 99\\n' >\"$1\"\n"), 0o755)
	if code, _, _ := h.run("config", "edit"); code != ExitError {
		t.Fatalf("invalid edit must refuse: %d", code)
	}
	b, _ = os.ReadFile(cfgPath)
	if !strings.Contains(string(b), "retention_days: 45") {
		t.Fatalf("invalid edit overwrote config: %s", b)
	}
	if code, _, _ := h.run("config", "bogus"); code != ExitUsage {
		t.Fatalf("unknown subcommand: %d", code)
	}
}

func TestEditInEditorKeepsRejectedEdit(t *testing.T) {
	h := newHarness(t)
	script := filepath.Join(t.TempDir(), "ed.sh")
	os.WriteFile(script, []byte("#!/bin/sh\nprintf 'not: [valid' > \"$1\"\n"), 0o700)
	atTerminal(t)
	h.env["EDITOR"] = script
	code, _, errs := h.run("config", "edit")
	if code != ExitError || !strings.Contains(errs, "kept in") {
		t.Fatalf("code=%d errs=%q", code, errs)
	}
	i := strings.Index(errs, "kept in ")
	kept := strings.TrimSpace(strings.SplitN(errs[i+len("kept in "):], "\n", 2)[0])
	kept = strings.Trim(kept, ")")
	b, err := os.ReadFile(kept)
	if err != nil || !strings.Contains(string(b), "not: [valid") {
		t.Fatalf("rejected edit not preserved at %q: %v %q", kept, err, b)
	}
	os.Remove(kept)
}

func TestEditCommandsNeedATerminal(t *testing.T) {
	for _, args := range [][]string{{"config", "edit"}, {"roles", "edit", "writer"}} {
		h := newHarness(t)
		marker := filepath.Join(t.TempDir(), "ran")
		ed := filepath.Join(t.TempDir(), "ed.sh")
		os.WriteFile(ed, []byte("#!/bin/sh\n: >"+marker+"\n"), 0o700)
		h.env["EDITOR"] = ed
		code, _, errs := h.run(args...)
		if code != ExitUsage || !strings.Contains(errs, "needs a terminal") {
			t.Errorf("%v: %d %q", args, code, errs)
		}
		if _, err := os.Stat(marker); !os.IsNotExist(err) {
			t.Errorf("%v started the editor", args)
		}
	}
}

func atTerminal(t *testing.T) {
	old := editorTTY
	editorTTY = func(io.Reader) bool { return true }
	t.Cleanup(func() { editorTTY = old })
}

func TestSettingsSavedAtTheSameTimeAllSurvive(t *testing.T) {
	h := newHarness(t)
	want := map[string]string{"retention_days": "31", "providers::claude::max_sessions": "7", "providers::claude::quota_ceiling_pct": "81", "providers::claude::stop_ceiling_pct": "97", "dashboard::port": "6901"}
	for round := range 5 {
		if code, _, errs := h.run("config", "init", "--force"); code != ExitOK {
			t.Fatalf("round %d: %d %q", round, code, errs)
		}
		var wg sync.WaitGroup
		for key, value := range want {
			wg.Add(1)
			go func() {
				defer wg.Done()
				if code, _, errs := h.run("config", "set", key, value); code != ExitOK {
					t.Errorf("%s: %d %q", key, code, errs)
				}
			}()
		}
		wg.Wait()
		_, out, _ := h.run("config", "show", "--effective", "--json")
		for key, value := range want {
			leaf := key[strings.LastIndex(key, ":")+1:]
			if !strings.Contains(strings.ReplaceAll(out, " ", ""), `"`+leaf+`":`+value) {
				t.Fatalf("round %d: %s was lost", round, key)
			}
		}
	}
}
