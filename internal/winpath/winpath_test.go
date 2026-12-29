package winpath

import (
	"strings"
	"testing"
)

func TestVerbatim(t *testing.T) {
	long := `C:\` + strings.Repeat(`folder-name-x\`, 20) + `file.txt`
	cases := []struct{ in, want string }{
		{`C:\Users\x\file.txt`, `C:\Users\x\file.txt`},                           // ordinary: unchanged
		{`C:\Users\x\trailing dot.`, `\\?\C:\Users\x\trailing dot.`},             // T2 finding
		{`C:\Users\x\space at end \f.txt`, `\\?\C:\Users\x\space at end \f.txt`}, // folder ends with a space
		{`C:\Users\x\name.txt.`, `\\?\C:\Users\x\name.txt.`},
		{long, `\\?\` + long},                                // long path as before
		{`\\server\share\dot.`, `\\?\UNC\server\share\dot.`}, // UNC
		{`\\?\C:\already\dot.`, `\\?\C:\already\dot.`},       // already verbatim
		{`C:\a\..\dot.`, `C:\a\..\dot.`},                     // not clean: left alone
		{`C:/a/dot.`, `C:/a/dot.`},                           // forward slashes: left alone
		{`relative\dot.`, `relative\dot.`},                   // relative: left alone
		{`C:\`, `C:\`},                                       // drive root
		{`C:\Users\x\.hidden`, `C:\Users\x\.hidden`},         // leading dot is fine
	}
	for _, c := range cases {
		if got := Verbatim(c.in); got != c.want {
			t.Errorf("Verbatim(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
