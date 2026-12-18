//go:build !windows

package listing

import (
	"io/fs"
	"os"
)

// Non-Windows stubs so the package builds and its tests run anywhere.

func attrString(fs.FileInfo) string { return "" }

func isLink(_ string, info fs.FileInfo) bool { return info.Mode()&fs.ModeSymlink != 0 }

func linkIsDir(path string, info fs.FileInfo) bool {
	t, err := os.Stat(path)
	return err == nil && t.IsDir()
}

func longPath(p string) string { return p }

// Drives returns no drives outside Windows.
func Drives() []Entry { return nil }

func notReady(error) bool { return false }
