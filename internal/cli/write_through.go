package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"acp/internal/constants"
	"acp/internal/utils"
)

func writeThrough(path string, data []byte, mode fs.FileMode) error {
	target, err := followLinks(path)
	if err != nil {
		return err
	}
	fi, err := os.Stat(target)
	switch {
	case err == nil:
		mode = fi.Mode().Perm()
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	return utils.WriteFileAtomic(target, data, mode, 0o700)
}

func followLinks(path string) (string, error) {
	next := path
	for range constants.SYMLINK_MAX_DEPTH {
		to, err := os.Readlink(next)
		if err != nil {
			return next, nil
		}
		if !filepath.IsAbs(to) {
			dir, err := filepath.EvalSymlinks(filepath.Dir(next))
			if err != nil {
				return "", err
			}
			to = filepath.Join(dir, to)
		}
		next = to
	}
	return "", fmt.Errorf("%s: %w", path, syscall.ELOOP)
}
