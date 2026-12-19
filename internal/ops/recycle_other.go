//go:build !windows

package ops

import "errors"

// HasRecycleBin: only Windows is supported.
func HasRecycleBin(string) bool { return false }

// Recycle: only Windows is supported.
func Recycle(uintptr, DeletePlan) error {
	return errors.New("Recycle Bin is only available on Windows")
}
