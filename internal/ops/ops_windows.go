package ops

import (
	"errors"
	"strings"
	"syscall"
	"unsafe"
)

const sep = `\`

var pMoveFileExW = syscall.NewLazyDLL("kernel32.dll").NewProc("MoveFileExW")

// renameNoReplace uses MoveFileExW without MOVEFILE_REPLACE_EXISTING, so
// Windows itself refuses if the target exists (no gap between check and act).
// os.Rename is not used: on Windows it replaces existing files.
func renameNoReplace(src, dst string, caseOnly bool) error {
	s, err := syscall.UTF16PtrFromString(src)
	if err != nil {
		return err
	}
	d, err := syscall.UTF16PtrFromString(dst)
	if err != nil {
		return err
	}
	r, _, e := pMoveFileExW.Call(uintptr(unsafe.Pointer(s)), uintptr(unsafe.Pointer(d)), 0)
	if r != 0 {
		return nil
	}
	if errors.Is(e, syscall.ERROR_ALREADY_EXISTS) || errors.Is(e, syscall.ERROR_FILE_EXISTS) {
		return ErrExists
	}
	return e
}

// long adds the \\?\ prefix to long absolute paths so they work even where
// the long-path setting is off. Short paths are left as they are.
func long(p string) string {
	if len(p) < 240 || strings.HasPrefix(p, `\\?\`) {
		return p
	}
	if strings.HasPrefix(p, `\\`) {
		return `\\?\UNC\` + p[2:]
	}
	return `\\?\` + p
}

// ERROR_NOT_SAME_DEVICE: the rename would cross drives.
func isCrossDevice(err error) bool { return errors.Is(err, syscall.Errno(17)) }
