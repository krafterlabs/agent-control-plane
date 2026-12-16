package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"acp/internal/constants"
	"acp/internal/store"
	"acp/internal/task"
)

func Migrate(ctx context.Context, getenv Env) (string, error) {
	m, err := prepareMove(ctx, getenv)
	if err != nil || m == nil {
		return "", err
	}
	return m.commit()
}

func prepareMove(ctx context.Context, getenv Env) (*move, error) {
	home := getenv(constants.ENV_HOME)
	if getenv(constants.ENV_ACP_HOME) != "" || getenv(constants.ENV_ACP_INSTALL_HOME) != "" || !filepath.IsAbs(home) {
		return nil, nil
	}
	root := filepath.Join(home, constants.HOME_DIR)
	if exists(root) {
		return nil, nil
	}
	cfg, st := legacyDirs(getenv, home)
	m := &move{root: root}
	for _, d := range []string{cfg, st} {
		if exists(d) {
			m.srcs = append(m.srcs, d)
		}
	}
	if len(m.srcs) == 0 {
		return nil, nil
	}
	for _, d := range []*string{&cfg, &st} {
		if !exists(*d) {
			continue
		}
		r, err := filepath.EvalSymlinks(*d)
		if err != nil {
			return nil, m.failed(err)
		}
		*d = r
	}
	m.ledger = filepath.Join(st, constants.HOME_LEDGER_FILE)
	dirs := []string{}
	for _, d := range []string{cfg, st} {
		if isDir(d) {
			dirs = append(dirs, d)
		} else if exists(d) {
			return nil, m.failed(errors.New(d + " is not a directory"))
		}
	}
	tmp, err := os.MkdirTemp(home, constants.HOME_MIGRATE_PREFIX)
	if err != nil {
		return nil, fmt.Errorf("move to %s: %w", root, err)
	}
	m.tmp = tmp
	if m.stamp, err = fillRoot(ctx, tmp, dirs, st); err != nil {
		os.RemoveAll(tmp)
		return nil, m.failed(err)
	}
	return m, nil
}

func (m *move) commit() (string, error) {
	defer os.RemoveAll(m.tmp)
	if ledgerStamp(m.ledger) != m.stamp {
		return "", m.failed(errors.New("ledger " + m.ledger + " changed during the copy"))
	}
	if exists(m.root) {
		return "", nil
	}
	if err := os.Rename(m.tmp, m.root); err != nil {
		if exists(m.root) {
			return "", nil
		}
		return "", m.failed(err)
	}
	return fmt.Sprintf("moved ACP data from %s to %s; the old directories were left untouched and can be removed", strings.Join(m.srcs, " and "), m.root), nil
}

func (m *move) failed(err error) error {
	return fmt.Errorf("move to %s: %w; nothing changed, still using %s", m.root, err, strings.Join(m.srcs, " and "))
}

func fillRoot(ctx context.Context, tmp string, srcs []string, st string) (string, error) {
	if err := os.Chmod(tmp, 0o700); err != nil {
		return "", err
	}
	stamp, err := copyLedger(ctx, st, tmp)
	if err != nil {
		return "", err
	}
	skip := map[string]bool{}
	for _, s := range constants.HOME_LEDGER_SUFFIXES {
		skip[filepath.Join(st, constants.HOME_LEDGER_FILE+s)] = true
	}
	for _, src := range srcs {
		if err := copyTree(src, tmp, skip); err != nil {
			return "", err
		}
	}
	for _, src := range srcs {
		if err := verifyTree(src, tmp, skip); err != nil {
			return "", err
		}
	}
	return stamp, nil
}

func copyLedger(ctx context.Context, st, tmp string) (string, error) {
	src := filepath.Join(st, constants.HOME_LEDGER_FILE)
	if !exists(src) {
		return ledgerStamp(src), nil
	}
	dst := filepath.Join(tmp, constants.HOME_LEDGER_FILE)
	stamp, err := snapshotLedger(src, dst)
	if err != nil {
		return "", err
	}
	if err := quickCheck(ctx, dst); err != nil {
		return "", fmt.Errorf("copy of ledger %s: %w", src, err)
	}
	s, err := store.Open(ctx, dst)
	if err != nil {
		return "", fmt.Errorf("copy of ledger %s: %w", src, err)
	}
	defer s.Close()
	var all []task.Ticket
	if err := s.View(ctx, func(tx *store.Tx) (e error) { all, e = tx.List(); return }); err != nil {
		return "", fmt.Errorf("copy of ledger %s: %w", src, err)
	}
	var live []task.Ticket
	for _, t := range all {
		if t.State.HoldsCapacity() {
			live = append(live, t)
		}
	}
	if len(live) == 0 {
		return stamp, nil
	}
	ids := make([]string, len(live))
	for i, t := range live {
		ids[i] = t.ID + " (" + string(t.State) + ")"
	}
	return "", fmt.Errorf("refusing to move while tickets hold capacity in %s: %s; close them, then run acp again", src, strings.Join(ids, ", "))
}

func snapshotLedger(src, dst string) (string, error) {
	for try := 0; try < constants.HOME_LEDGER_TRIES; try++ {
		before := ledgerStamp(src)
		for _, s := range constants.HOME_LEDGER_SUFFIXES[:2] {
			os.Remove(dst + s)
			if !exists(src + s) {
				continue
			}
			if err := copyFile(src+s, dst+s, 0o600); err != nil {
				return "", err
			}
		}
		if ledgerStamp(src) == before {
			return before, nil
		}
	}
	return "", errors.New("ledger " + src + " kept changing while it was copied; try again when acp is idle")
}

func quickCheck(ctx context.Context, path string) error {
	db, err := sql.Open("sqlite", "file:"+path)
	if err != nil {
		return err
	}
	defer db.Close()
	var res string
	if err := db.QueryRowContext(ctx, "PRAGMA quick_check").Scan(&res); err != nil {
		return err
	}
	if res != "ok" {
		return errors.New("quick_check: " + res)
	}
	return nil
}

func ledgerStamp(src string) string {
	var b strings.Builder
	for _, s := range constants.HOME_LEDGER_SUFFIXES[:2] {
		if fi, err := os.Stat(src + s); err == nil {
			fmt.Fprintf(&b, "%d/%d;", fi.Size(), fi.ModTime().UnixNano())
		} else {
			b.WriteString("-;")
		}
	}
	return b.String()
}
