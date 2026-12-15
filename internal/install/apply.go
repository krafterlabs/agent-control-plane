package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
)

func (l Layout) Apply(items []Item, opt Options) ([]Action, error) {
	unlock, err := l.lock()
	if err != nil {
		return nil, err
	}
	defer unlock()
	if err := l.recover(); err != nil {
		return nil, err
	}
	acts, err := l.Plan(items)
	if err != nil {
		return nil, err
	}
	if len(Conflicts(acts)) > 0 {
		return acts, conflictErr(acts)
	}
	var todo []Action
	for _, a := range acts {
		if a.Op != "noop" {
			todo = append(todo, a)
		}
	}
	if len(todo) == 0 {
		return acts, nil
	}
	m, err := l.loadManifest()
	if err != nil {
		return nil, err
	}
	g := m.Generation + 1
	dir := l.genDir(g)
	os.RemoveAll(dir)
	rec := genRecord{Generation: g}

	for _, a := range todo {
		ch := change{Rel: a.Rel, Hooked: a.item != nil && a.item.IsHooks}
		if b, err := os.ReadFile(l.abs(a.Rel)); err == nil {
			ch.Had = true
			if err := writeAtomic(filepath.Join(dir, "backup", filepath.FromSlash(a.Rel)), b, 0o600); err != nil {
				return nil, err
			}
		}
		rec.Changes = append(rec.Changes, ch)
	}
	rb, _ := json.Marshal(rec)
	if err := writeAtomic(filepath.Join(dir, "changes.json"), rb, 0o600); err != nil {
		return nil, err
	}

	if err := writeAtomic(filepath.Join(l.StateDir, "pending.json"), rb, 0o600); err != nil {
		return nil, err
	}
	next := newManifest()
	next.Generation = g
	next.ACPVersion = opt.Version
	for k, v := range m.Files {
		next.Files[k] = v
	}
	for k, v := range m.Hooks {
		next.Hooks[k] = v
	}
	n := 0
	for _, a := range todo {
		if opt.FailAfter > 0 && n >= opt.FailAfter {
			return acts, errors.New("install: injected failure")
		}
		n++
		switch a.Op {
		case "create", "update":
			mode := fs.FileMode(0o644)
			if a.item != nil {
				mode = a.item.Mode
			}
			if a.item != nil && a.item.IsHooks {
				mode = existingMode(l.abs(a.Rel), mode)
			}
			if err := writeAtomic(l.abs(a.Rel), a.next, mode); err != nil {
				return acts, err
			}
			if a.item.IsHooks {
				next.Hooks[a.Rel] = a.item.Hooks
			} else {
				next.Files[a.Rel] = fileEntry{SHA: sha(a.next), Mode: mode}
			}
		case "remove":
			if err := os.Remove(l.abs(a.Rel)); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return acts, err
			}
			delete(next.Files, a.Rel)
		}
	}

	for _, a := range acts {
		if a.Op == "noop" && a.item != nil && a.item.IsHooks {
			next.Hooks[a.Rel] = a.item.Hooks
		}
		if a.Op == "noop" && a.item != nil && !a.item.IsHooks {
			if _, ok := next.Files[a.Rel]; !ok {
				next.Files[a.Rel] = fileEntry{SHA: sha(a.item.Content), Mode: a.item.Mode}
			}
		}
	}
	mb, _ := json.MarshalIndent(next, "", "  ")
	if err := writeAtomic(filepath.Join(dir, "manifest.json"), mb, 0o600); err != nil {
		return acts, err
	}
	if err := l.saveManifest(next); err != nil {
		return acts, err
	}
	os.Remove(filepath.Join(l.StateDir, "pending.json"))
	return acts, nil
}

func (l Layout) Rollback(target *int, dryRun bool) ([]string, error) {
	if !dryRun {
		unlock, err := l.lock()
		if err != nil {
			return nil, err
		}
		defer unlock()
		if err := l.recover(); err != nil {
			return nil, err
		}
	}
	m, err := l.loadManifest()
	if err != nil {
		return nil, err
	}
	to := m.Generation - 1
	if target != nil {
		to = *target
	}
	if m.Generation == 0 && (target == nil || *target == 0) || target != nil && *target == m.Generation {
		return []string{"nothing to roll back"}, nil
	}
	if to < 0 || to >= m.Generation {
		return nil, fmt.Errorf("install: cannot roll back from generation %d to %d", m.Generation, to)
	}
	var did []string
	cur := m
	for g := m.Generation; g > to; g-- {
		prev := newManifest()
		if g-1 > 0 {
			b, err := os.ReadFile(filepath.Join(l.genDir(g-1), "manifest.json"))
			if err != nil {
				return did, fmt.Errorf("install: generation %d manifest missing: %w", g-1, err)
			}
			if err := json.Unmarshal(b, prev); err != nil {
				return did, err
			}
		}
		if err := l.checkDrift(g, cur); err != nil {
			return did, err
		}
		did = append(did, fmt.Sprintf("undo generation %d", g))
		if !dryRun {
			notes, err := l.restoreGeneration(g, prev, cur, false)
			did = append(did, notes...)
			if err != nil {
				return did, err
			}
			if err := l.saveManifest(prev); err != nil {
				return did, err
			}
		}
		cur = prev
	}
	return did, nil
}

func (l Layout) genDir(g int) string { return filepath.Join(l.StateDir, fmt.Sprintf("gen-%d", g)) }

func writeAtomic(path string, b []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".acp-tmp-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(mode); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func (l Layout) saveManifest(m *Manifest) error {
	b, _ := json.MarshalIndent(m, "", "  ")
	return writeAtomic(filepath.Join(l.StateDir, "manifest.json"), b, 0o600)
}

func (l Layout) lock() (unlock func(), err error) {
	if err := os.MkdirAll(l.StateDir, 0o700); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(l.StateDir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		return nil, ErrLocked
	}
	return func() { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}

func (l Layout) restoreGeneration(g int, prev, cur *Manifest, exact bool) ([]string, error) {
	b, err := os.ReadFile(filepath.Join(l.genDir(g), "changes.json"))
	if err != nil {
		return nil, fmt.Errorf("install: generation %d record missing: %w", g, err)
	}
	var rec genRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		return nil, err
	}
	var notes []string
	for _, ch := range rec.Changes {
		path := l.abs(ch.Rel)
		if ch.Rel == binaryRel && !exact && cur != nil {
			if e, owned := cur.Files[ch.Rel]; owned {
				if disk, err := os.ReadFile(path); err == nil && sha(disk) != e.SHA {
					notes = append(notes, fmt.Sprintf("left %s alone: it changed since setup", ch.Rel))
					continue
				}
			}
		}
		if ch.Hooked && !exact {
			disk, _ := os.ReadFile(path)
			merged, err := mergeHooks(ch.Rel, disk, prev.Hooks[ch.Rel])
			if err != nil {
				return notes, err
			}
			if !ch.Had && len(prev.Hooks[ch.Rel]) == 0 && strings.TrimSpace(string(merged)) == "{}" {
				os.Remove(path)
				l.pruneEmptyDirs(filepath.Dir(path))
				continue
			}
			if err := writeAtomic(path, merged, existingMode(path, 0o600)); err != nil {
				return notes, err
			}
			continue
		}
		if ch.Had {
			orig, err := os.ReadFile(filepath.Join(l.genDir(g), "backup", filepath.FromSlash(ch.Rel)))
			if err != nil {
				return notes, err
			}
			mode := fs.FileMode(0o644)
			if e, ok := prev.Files[ch.Rel]; ok {
				mode = e.Mode
			} else if fi, err := os.Stat(path); err == nil {
				mode = fi.Mode().Perm()
			}
			if err := writeAtomic(path, orig, mode); err != nil {
				return notes, err
			}
		} else {
			os.Remove(path)
			l.pruneEmptyDirs(filepath.Dir(path))
		}
	}
	return notes, nil
}

func (l Layout) pruneEmptyDirs(dir string) {
	for dir != l.Home && strings.HasPrefix(dir, l.Home) {
		if err := os.Remove(dir); err != nil {
			return
		}
		dir = filepath.Dir(dir)
	}
}

func (l Layout) recover() error {
	pend := filepath.Join(l.StateDir, "pending.json")
	b, err := os.ReadFile(pend)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var rec genRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		return err
	}
	m, err := l.loadManifest()
	if err != nil {
		return err
	}
	if _, err := l.restoreGeneration(rec.Generation, m, nil, true); err != nil {
		return fmt.Errorf("install: recovering interrupted apply: %w", err)
	}
	return os.Remove(pend)
}

func (l Layout) checkDrift(g int, cur *Manifest) error {
	b, err := os.ReadFile(filepath.Join(l.genDir(g), "changes.json"))
	if err != nil {
		return fmt.Errorf("install: generation %d record missing: %w", g, err)
	}
	var rec genRecord
	if err := json.Unmarshal(b, &rec); err != nil {
		return err
	}
	var bad []string
	for _, ch := range rec.Changes {
		if ch.Rel == binaryRel {
			continue
		}
		disk, err := os.ReadFile(l.abs(ch.Rel))
		if ch.Hooked {
			if err == nil && !sameMap(ownedHooks(ch.Rel, disk), cur.Hooks[ch.Rel]) {
				bad = append(bad, ch.Rel)
			}
			continue
		}
		e, owned := cur.Files[ch.Rel]
		if !owned {
			continue
		}
		if err != nil || sha(disk) != e.SHA {
			bad = append(bad, ch.Rel)
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		return fmt.Errorf("install: refusing rollback, managed files drifted: %s", strings.Join(bad, ", "))
	}
	return nil
}

func existingMode(path string, def fs.FileMode) fs.FileMode {
	if fi, err := os.Stat(path); err == nil {
		return fi.Mode().Perm()
	}
	return def
}
