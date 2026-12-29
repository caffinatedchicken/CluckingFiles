package ops

import (
	"errors"
	"github.com/caffinatedchicken/CluckingFiles/internal/winpath"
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

// long returns the verbatim (\\?\) form of p when Windows' normal path
// parsing would break it: long paths, and names ending with a dot or a space
// (see internal/winpath). Other paths are left as they are.
func long(p string) string { return winpath.Verbatim(p) }

// ERROR_NOT_SAME_DEVICE: the rename would cross drives.
func isCrossDevice(err error) bool { return errors.Is(err, syscall.Errno(17)) }
