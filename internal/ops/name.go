// Package ops changes files. Everything the UI does to the file system goes
// through here (AGENTS.md). M1b-1: new folder and rename.
package ops

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// Problem says why a name cannot be used. NameOK means it can.
type Problem int

const (
	NameOK       Problem = iota
	NameEmpty            // empty or only spaces
	NameDots             // "." or ".."
	NameBadChar          // contains < > : " / \ | ? * or a control character
	NameReserved         // CON, NUL, COM1 … – also with an extension (NUL.txt)
	NameTrailing         // ends with a space or a dot; Windows would silently drop it
	NameTooLong          // more than 255 UTF-16 units
	NameSpoof            // contains invisible direction or zero-width characters
)

var reserved = map[string]bool{"CON": true, "PRN": true, "AUX": true, "NUL": true, "CONIN$": true, "CONOUT$": true}

func init() {
	for _, d := range "123456789¹²³" {
		reserved["COM"+string(d)] = true
		reserved["LPT"+string(d)] = true
	}
}

// CheckName tells whether name can be used as a single file or folder name
// on Windows. It is strict on purpose: a name that Windows accepts but
// changes, or that looks different from what it is, is refused.
func CheckName(name string) Problem {
	if strings.TrimSpace(name) == "" {
		return NameEmpty
	}
	if name == "." || name == ".." {
		return NameDots
	}
	for _, r := range name {
		switch {
		case r < 0x20, r == 0x7F, strings.ContainsRune(`<>:"/\|?*`, r):
			return NameBadChar
		case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069, r == 0x200E, r == 0x200F,
			r == 0x200B, r == 0x200C, r == 0x200D, r == 0xFEFF, r == 0x061C:
			return NameSpoof
		case r == utf8.RuneError:
			return NameBadChar
		}
	}
	if last, _ := utf8.DecodeLastRuneInString(name); last == '.' || unicode.IsSpace(last) {
		return NameTrailing
	}
	stem := name
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	if reserved[strings.ToUpper(strings.TrimRight(stem, " "))] {
		return NameReserved
	}
	n := 0
	for _, r := range name {
		n++
		if r > 0xFFFF {
			n++
		}
	}
	if n > 255 {
		return NameTooLong
	}
	return NameOK
}
