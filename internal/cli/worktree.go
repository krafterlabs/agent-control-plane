package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"acp/internal/constants"
	"acp/internal/task"
)

var worktreeSlugDrop = regexp.MustCompile(`[^a-z0-9]+`)

func addWorktree(ctx context.Context, stateDir string, br *task.Brief, io IO) (drop func(), err error) {
	if slices.ContainsFunc(br.Scope.Paths, filepath.IsAbs) {
		return nil, errors.New(constants.WORKTREE_ERR_ABS_PATHS)
	}
	found, err := git(ctx, br.CWD, "rev-parse", "--show-toplevel", "--show-prefix")
	if err != nil {
		return nil, fmt.Errorf(constants.WORKTREE_ERR_REPO_FMT, err)
	}
	top, prefix, _ := strings.Cut(found, "\n")
	id := make([]byte, constants.WORKTREE_ID_BYTES)
	if _, err := rand.Read(id); err != nil {
		return nil, err
	}
	name := br.Name
	if name == "" {
		name = br.Role
	}
	slug := strings.Trim(worktreeSlugDrop.ReplaceAllString(strings.ToLower(name), "-"), "-") + "-" + hex.EncodeToString(id)
	root := filepath.Join(stateDir, constants.WORKTREE_DIR)
	if err := os.MkdirAll(root, 0o700); err != nil {
		return nil, err
	}
	path := filepath.Join(root, filepath.Base(top)+"-"+slug)
	branch := constants.WORKTREE_BRANCH_PREFIX + slug
	if _, err := git(ctx, top, "worktree", "add", "-q", "-b", branch, path, "HEAD"); err != nil {
		return nil, fmt.Errorf(constants.WORKTREE_ERR_REPO_FMT, err)
	}
	drop = func() {
		git(context.WithoutCancel(ctx), top, "worktree", "remove", "--force", path)
		git(context.WithoutCancel(ctx), top, "branch", "-D", branch)
	}
	if dirty, err := git(ctx, top, "status", "--porcelain"); err == nil && dirty != "" {
		fmt.Fprintln(io.Err, constants.WORKTREE_DIRTY_NOTE)
	}
	br.CWD = filepath.Join(path, prefix)
	if err := os.MkdirAll(br.CWD, 0o755); err != nil {
		drop()
		return nil, err
	}
	br.Text += fmt.Sprintf(constants.WORKTREE_BRIEF_FMT, branch)
	fmt.Fprintf(io.Err, constants.WORKTREE_NOTE_FMT, path, branch)
	return drop, nil
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		reason, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
		if reason == "" {
			reason = err.Error()
		}
		return "", errors.New(reason)
	}
	return strings.TrimSpace(string(out)), nil
}
