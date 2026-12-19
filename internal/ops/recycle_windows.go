package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	shell32           = syscall.NewLazyDLL("shell32.dll")
	pSHFileOperationW = shell32.NewProc("SHFileOperationW")
	pSHQueryRecycleBn = shell32.NewProc("SHQueryRecycleBinW")
)

type shFileOpStruct struct {
	Hwnd                 uintptr
	Func                 uint32
	From                 *uint16
	To                   *uint16
	Flags                uint16
	AnyOperationsAborted int32
	NameMappings         uintptr
	ProgressTitle        *uint16
}

type shQueryRBInfo struct {
	Size     uint32
	Bytes    int64
	NumItems int64
}

const (
	foDelete          = 3
	fofNoConfirmation = 0x0010
	fofAllowUndo      = 0x0040
	fofWantNukeWarn   = 0x4000 // warn if an item would be destroyed instead of recycled – overrides NOCONFIRMATION for that case
)

// HasRecycleBin asks Windows whether the drive holding path has a Recycle Bin.
func HasRecycleBin(path string) bool {
	root := filepath.VolumeName(path) + `\`
	info := shQueryRBInfo{Size: uint32(unsafe.Sizeof(shQueryRBInfo{}))}
	r, _, _ := pSHQueryRecycleBn.Call(uintptr(unsafe.Pointer(syscall.StringToUTF16Ptr(root))), uintptr(unsafe.Pointer(&info)))
	return r == 0 // S_OK
}

// Recycle moves the planned items to the Recycle Bin through the Windows
// shell, the same way Explorer does. Windows itself warns before anything
// would be deleted permanently instead (too big, no Recycle Bin), and the
// user can say no. owner is the window the warning belongs to.
func Recycle(owner uintptr, p DeletePlan) error {
	if len(p.Paths) == 0 {
		return nil
	}
	if len(p.TooLong) > 0 {
		return fmt.Errorf("path too long for the Recycle Bin: %s", p.TooLong[0])
	}
	if !HasRecycleBin(p.Paths[0]) {
		return ErrNoRecycleBin
	}
	var from []uint16
	for _, s := range p.Paths {
		u, err := syscall.UTF16FromString(s) // ends with one NUL
		if err != nil {
			return err
		}
		from = append(from, u...)
	}
	from = append(from, 0) // the list ends with a second NUL
	op := shFileOpStruct{Hwnd: owner, Func: foDelete, From: &from[0], Flags: fofAllowUndo | fofNoConfirmation | fofWantNukeWarn}
	r, _, _ := pSHFileOperationW.Call(uintptr(unsafe.Pointer(&op)))
	if op.AnyOperationsAborted != 0 {
		return ErrAborted
	}
	if r != 0 {
		return fmt.Errorf("Windows shell error 0x%X", r)
	}
	// Check instead of trusting: every item must be gone.
	for _, s := range p.Paths {
		if _, err := os.Lstat(s); err == nil {
			return fmt.Errorf("still there after delete: %s", s)
		}
	}
	return nil
}
