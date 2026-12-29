// Package winpath decides when a Windows path must be passed in its verbatim
// form (\\?\ prefix). Pure string logic, so it is tested on every platform.
package winpath

import "strings"

// Verbatim returns p with the \\?\ (or \\?\UNC\) prefix when Windows' normal
// path parsing would break it:
//   - long paths (240+ characters, ARCHITECTURE AD-5), and
//   - a name that ends with a dot or a space ("trailing dot.", "name "):
//     the normal Win32 functions strip those silently, so CreateFile would
//     look for a different file (found by the M1 torture test, T2).
//
// Only absolute, clean paths are converted (drive letter or UNC, backslashes,
// no "." or ".." parts), because \\?\ turns off all normalisation.
func Verbatim(p string) string {
	if strings.HasPrefix(p, `\\?\`) || !(len(p) >= 240 || hasTrailingDotOrSpace(p)) {
		return p
	}
	if !clean(p) {
		return p
	}
	if strings.HasPrefix(p, `\\`) {
		return `\\?\UNC\` + p[2:]
	}
	return `\\?\` + p
}

func hasTrailingDotOrSpace(p string) bool {
	for _, part := range strings.Split(p, `\`) {
		if part == "" || part == "." || part == ".." || (len(part) == 2 && part[1] == ':') {
			continue
		}
		if last := part[len(part)-1]; last == '.' || last == ' ' {
			return true
		}
	}
	return false
}

func clean(p string) bool {
	if strings.Contains(p, "/") {
		return false
	}
	var rest string
	switch {
	case len(p) >= 3 && p[1] == ':' && p[2] == '\\' && isLetter(p[0]):
		rest = p[3:]
	case strings.HasPrefix(p, `\\`) && len(p) > 2:
		rest = p[2:]
	default:
		return false // relative or drive-relative ("C:foo")
	}
	for _, part := range strings.Split(rest, `\`) {
		if part == "." || part == ".." {
			return false
		}
	}
	return true
}

func isLetter(b byte) bool { return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') }
