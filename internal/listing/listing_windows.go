package listing

import (
	"errors"
	"io/fs"
	"os"
	"strings"
	"syscall"
)

const (
	attrReadOnly  = 0x1
	attrHidden    = 0x2
	attrSystem    = 0x4
	attrArchive   = 0x20
	attrReparse   = 0x400
	attrCompress  = 0x800
	attrEncrypted = 0x4000
)

func winAttr(info fs.FileInfo) uint32 {
	if d, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		return d.FileAttributes
	}
	return 0
}

func attrString(info fs.FileInfo) string {
	a := winAttr(info)
	var b strings.Builder
	for _, f := range []struct {
		bit uint32
		c   byte
	}{{attrReadOnly, 'R'}, {attrHidden, 'H'}, {attrSystem, 'S'}, {attrArchive, 'A'}, {attrCompress, 'C'}, {attrEncrypted, 'E'}, {attrReparse, 'L'}} {
		if a&f.bit != 0 {
			b.WriteByte(f.c)
		}
	}
	return b.String()
}

const (
	tagMountPoint = 0xA0000003 // junctions and volume mount points
	tagSymlink    = 0xA000000C
)

// isLink reports whether the entry is a symbolic link or junction. Other
// reparse points (OneDrive placeholders, dedup files) are ordinary files
// and folders for the user, so only these two tags count.
func isLink(path string, info fs.FileInfo) bool {
	if winAttr(info)&attrReparse == 0 {
		return false
	}
	p, err := syscall.UTF16PtrFromString(longPath(path))
	if err != nil {
		return false
	}
	var fd syscall.Win32finddata
	h, err := syscall.FindFirstFile(p, &fd)
	if err != nil {
		return info.Mode()&fs.ModeSymlink != 0
	}
	syscall.FindClose(h)
	return fd.Reserved0 == tagMountPoint || fd.Reserved0 == tagSymlink
}

// linkIsDir reports whether a link points at a folder. Only the target's
// type is read (one Stat); nothing below it is visited.
func linkIsDir(path string, info fs.FileInfo) bool {
	if info.IsDir() {
		return true
	}
	t, err := os.Stat(longPath(path))
	return err == nil && t.IsDir()
}

// longPath adds the \\?\ prefix so paths longer than 260 characters work
// (ARCHITECTURE AD-5). Go's os package also does this, but explicitly is
// clearer for UNC paths.
func longPath(p string) string {
	if strings.HasPrefix(p, `\\?\`) || len(p) < 240 {
		return p
	}
	if strings.HasPrefix(p, `\\`) {
		return `\\?\UNC\` + p[2:]
	}
	return `\\?\` + p
}

// Drives returns the drive list (the view above every root).
func Drives() []Entry {
	k := syscall.NewLazyDLL("kernel32.dll")
	mask, _, _ := k.NewProc("GetLogicalDrives").Call()
	var out []Entry
	for i := 0; i < 26; i++ {
		if mask&(1<<uint(i)) != 0 {
			out = append(out, Entry{Name: string(rune('A'+i)) + `:\`, Kind: Drive, Size: -1})
		}
	}
	return out
}

// notReady reports ERROR_NOT_READY (21): a drive without a medium.
func notReady(err error) bool {
	var e syscall.Errno
	return errors.As(err, &e) && e == 21
}
