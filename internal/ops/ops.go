package ops

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

// ErrExists: something with that name is already there. Nothing was changed.
var ErrExists = errors.New("an item with that name already exists")

// NameError: the new name cannot be used. Nothing was changed.
type NameError struct {
	Name    string
	Problem Problem
}

func (e *NameError) Error() string {
	return fmt.Sprintf("name %q cannot be used (problem %d)", e.Name, e.Problem)
}

func checkNew(name string) error {
	if p := CheckName(name); p != NameOK {
		return &NameError{name, p}
	}
	return nil
}

// NewFolder creates dir\name. It never touches an existing item.
func NewFolder(dir, name string) (string, error) {
	if err := checkNew(name); err != nil {
		return "", err
	}
	full := join(dir, name)
	if err := os.Mkdir(long(full), 0o777); err != nil {
		if errors.Is(err, os.ErrExist) {
			return "", ErrExists
		}
		return "", err
	}
	return full, nil
}

// Rename renames dir\old to dir\new in the same folder. It never replaces an
// existing item; a change of letter case only (photo.JPG → photo.jpg) is
// allowed. A link is renamed itself, never its target.
func Rename(dir, old, new string) error {
	if new == old {
		return nil
	}
	if err := checkNew(new); err != nil {
		return err
	}
	src, dst := join(dir, old), join(dir, new)
	if _, err := os.Lstat(long(src)); err != nil {
		return err
	}
	caseOnly := strings.EqualFold(old, new)
	if !caseOnly {
		if _, err := os.Lstat(long(dst)); err == nil {
			return ErrExists
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return renameNoReplace(long(src), long(dst), caseOnly)
}

func join(dir, name string) string {
	if strings.HasSuffix(dir, `\`) || strings.HasSuffix(dir, "/") {
		return dir + name
	}
	return dir + sep + name
}
