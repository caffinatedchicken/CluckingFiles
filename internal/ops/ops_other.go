//go:build !windows

package ops

import (
	"errors"
	"os"
	"syscall"
)

const sep = "/"

func long(p string) string { return p }

// renameNoReplace on other systems is only used by tests: check, then rename.
// (Windows uses MoveFileExW, which refuses atomically.)
func renameNoReplace(src, dst string, caseOnly bool) error {
	if !caseOnly {
		if _, err := os.Lstat(dst); err == nil {
			return ErrExists
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return os.Rename(src, dst)
}

func isCrossDevice(err error) bool {
	var le *os.LinkError
	if errors.As(err, &le) {
		err = le.Err
	}
	return errors.Is(err, syscall.EXDEV)
}
