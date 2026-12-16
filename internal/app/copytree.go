package app

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func copyTree(src, dst string, skip map[string]bool) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if skip[p] {
			return nil
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		info, err := os.Lstat(p)
		if err != nil {
			return err
		}
		switch {
		case rel == ".":
			return nil
		case info.IsDir():
			if err := os.Mkdir(to, info.Mode().Perm()); err != nil && !(os.IsExist(err) && isDir(to)) {
				return err
			}
			return os.Chmod(to, info.Mode().Perm())
		case info.Mode()&fs.ModeSymlink != 0:
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(linkTarget(src, p, target), to)
		case info.Mode().IsRegular():
			if exists(to) {
				return fmt.Errorf("%s clashes with a file already copied from another directory", p)
			}
			return copyFile(p, to, info.Mode().Perm())
		}
		return fmt.Errorf("%s is not a regular file, directory or symlink", p)
	})
}

func verifyTree(src, dst string, skip map[string]bool) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil || skip[p] {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		to := filepath.Join(dst, rel)
		switch {
		case d.Type().IsRegular():
			a, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			b, err := os.ReadFile(to)
			if err != nil || !bytes.Equal(a, b) {
				return fmt.Errorf("copy of %s does not match: %v", p, err)
			}
		case d.Type()&fs.ModeSymlink != 0:
			a, aerr := os.Stat(p)
			b, berr := os.Stat(to)
			if (aerr == nil) != (berr == nil) || aerr == nil && a.IsDir() != b.IsDir() {
				return fmt.Errorf("copy of link %s does not resolve like the original: %v", p, berr)
			}
			if aerr == nil && a.Mode().IsRegular() {
				x, _ := os.ReadFile(p)
				y, _ := os.ReadFile(to)
				if !bytes.Equal(x, y) {
					return fmt.Errorf("copy of link %s points at different content", p)
				}
			}
		}
		return nil
	})
}

func linkTarget(root, link, target string) string {
	if filepath.IsAbs(target) {
		return target
	}
	abs := filepath.Join(filepath.Dir(link), target)
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return abs
	}
	return target
}

func copyFile(src, dst string, mode fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Chmod(mode); err != nil {
		out.Close()
		return err
	}
	if err := out.Sync(); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func isDir(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && fi.IsDir()
}
