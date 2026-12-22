// Package listing reads a folder into sorted entries for a pane.
// It only reads; it never changes anything on disk.
package listing

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Kind classifies an entry.
type Kind int

const (
	File Kind = iota
	Dir
	Up    // the ".." entry
	Drive // an entry in the drive list
	Link  // symbolic link or junction (reparse point) – never followed by operations
)

// Entry is one row in a pane.
type Entry struct {
	Name   string
	Kind   Kind
	Size   int64 // -1 when unknown or not applicable
	Mod    time.Time
	Attr   string // Windows attributes, e.g. "HS" (filled on Windows)
	LinkTo bool   // a link that points at a folder (navigable)
	Err    string // why the entry's details could not be read
}

// IsContainer reports whether Enter opens the entry as a folder.
func (e Entry) IsContainer() bool {
	return e.Kind == Dir || e.Kind == Up || e.Kind == Drive || (e.Kind == Link && e.LinkTo)
}

// Read lists dir. Root ("" = drive list) is handled by the caller.
// Entries that cannot be inspected are still listed, with Err set.
func Read(dir string) ([]Entry, error) {
	des, err := os.ReadDir(longPath(dir))
	if err != nil && len(des) == 0 {
		return nil, err
	}
	out := make([]Entry, 0, len(des)+1)
	out = append(out, Entry{Name: "..", Kind: Up, Size: -1})
	for _, de := range des {
		e := Entry{Name: de.Name(), Size: -1}
		info, ierr := de.Info()
		switch {
		case ierr != nil:
			e.Kind = File
			if de.IsDir() {
				e.Kind = Dir
			}
			e.Err = ierr.Error()
		default:
			e.Mod = info.ModTime()
			e.Attr = attrString(info)
			switch {
			case isLink(filepath.Join(dir, e.Name), info):
				e.Kind = Link
				e.LinkTo = linkIsDir(filepath.Join(dir, e.Name), info)
			case info.IsDir():
				e.Kind = Dir
			default:
				e.Kind = File
				e.Size = info.Size()
			}
		}
		out = append(out, e)
	}
	Sort(out)
	return out, nil
}

// Sort orders entries: ".." first, then folders (and folder links), then
// files; names case-insensitively, numbers in names in numeric order.
func Sort(es []Entry) {
	rank := func(e Entry) int {
		switch {
		case e.Kind == Up:
			return 0
		case e.Kind == Drive:
			return 1
		case e.IsContainer():
			return 2
		}
		return 3
	}
	sort.SliceStable(es, func(i, j int) bool {
		ri, rj := rank(es[i]), rank(es[j])
		if ri != rj {
			return ri < rj
		}
		return naturalLess(es[i].Name, es[j].Name)
	})
}

// naturalLess compares case-insensitively with digit runs as numbers,
// so "file2" sorts before "file10".
func naturalLess(a, b string) bool {
	a, b = strings.ToLower(a), strings.ToLower(b)
	for a != "" && b != "" {
		da, db := digitRun(a), digitRun(b)
		if da > 0 && db > 0 {
			na, nb := strings.TrimLeft(a[:da], "0"), strings.TrimLeft(b[:db], "0")
			if len(na) != len(nb) {
				return len(na) < len(nb)
			}
			if na != nb {
				return na < nb
			}
			a, b = a[da:], b[db:]
			continue
		}
		if a[0] != b[0] {
			return a[0] < b[0]
		}
		a, b = a[1:], b[1:]
	}
	return len(a) < len(b)
}

func digitRun(s string) int {
	n := 0
	for n < len(s) && s[n] >= '0' && s[n] <= '9' {
		n++
	}
	return n
}

// Parent returns the folder above p, or "" (the drive list) above a root
// such as `C:\` or `\\server\share\`.
func Parent(p string) string {
	p = strings.TrimRight(p, `\`)
	if p == "" || isVolume(p) {
		return ""
	}
	i := strings.LastIndex(p, `\`)
	if i < 0 {
		return ""
	}
	parent := p[:i]
	if isVolume(parent) || len(parent) == 2 && parent[1] == ':' {
		return parent + `\`
	}
	if parent == "" {
		return ""
	}
	return parent
}

// isVolume reports whether p (without trailing backslash) is a drive
// ("C:") or a UNC share root ("\\server\share").
func isVolume(p string) bool {
	if len(p) == 2 && p[1] == ':' {
		return true
	}
	if strings.HasPrefix(p, `\\`) {
		return strings.Count(strings.TrimPrefix(p, `\\`), `\`) <= 1
	}
	return false
}

// Join appends name to dir with exactly one backslash between them.
func Join(dir, name string) string { return join(dir, name) }

func join(dir, name string) string {
	if strings.HasSuffix(dir, `\`) || strings.HasSuffix(dir, "/") {
		return dir + name
	}
	return dir + `\` + name
}

// BaseName returns the last element of a Windows path.
func BaseName(p string) string {
	p = strings.TrimRight(p, `\`)
	if i := strings.LastIndex(p, `\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

// FormatSize renders a byte count compactly ("1.2 MB").
func FormatSize(n int64) string {
	if n < 0 {
		return ""
	}
	if n < 1024 {
		return strconv.FormatInt(n, 10) + " B"
	}
	units := []string{"KB", "MB", "GB", "TB", "PB"}
	f := float64(n) / 1024
	u := 0
	for f >= 1024 && u < len(units)-1 {
		f /= 1024
		u++
	}
	if f < 10 {
		return strconv.FormatFloat(f, 'f', 1, 64) + " " + units[u]
	}
	return strconv.FormatFloat(f, 'f', 0, 64) + " " + units[u]
}

// programExt are file types that run code when opened. Enter on these asks
// before starting them (ARCHITECTURE AD-8).
var programExt = map[string]bool{
	".exe": true, ".com": true, ".bat": true, ".cmd": true, ".msi": true, ".msix": true,
	".ps1": true, ".vbs": true, ".vbe": true, ".js": true, ".jse": true, ".wsf": true,
	".wsh": true, ".hta": true, ".scr": true, ".pif": true, ".cpl": true, ".lnk": true,
	".appx": true, ".appref-ms": true, ".jar": true, ".reg": true,
}

// IsProgram reports whether opening name would run code.
func IsProgram(name string) bool {
	i := strings.LastIndex(name, ".")
	if i < 0 {
		return false
	}
	return programExt[strings.ToLower(name[i:])]
}

// Visible makes characters that can disguise a file name visible:
// bidirectional overrides (U+202A–U+202E, U+2066–U+2069), zero-width
// characters and trailing spaces/dots (SECURITY.md).
func Visible(name string) string {
	var b strings.Builder
	changed := false
	for _, r := range name {
		switch {
		case r >= 0x202A && r <= 0x202E, r >= 0x2066 && r <= 0x2069, r == 0x200E, r == 0x200F:
			b.WriteString("⟦" + strconv.FormatInt(int64(r), 16) + "⟧")
			changed = true
		case r == 0x200B, r == 0x200C, r == 0x200D, r == 0xFEFF:
			b.WriteString("⟦0⟧")
			changed = true
		default:
			b.WriteRune(r)
		}
	}
	s := b.String()
	if t := strings.TrimRight(s, " ."); t != s {
		s = t + strings.Repeat("·", len(s)-len(t))
		changed = true
	}
	if !changed {
		return name
	}
	return s
}

// Reason classifies why a folder or file could not be opened, so the UI can
// say it in plain words; the raw error is still shown as a detail.
type Reason int

const (
	ReasonOther Reason = iota
	ReasonDenied
	ReasonNotFound
	ReasonNotReady // e.g. an empty card reader or DVD drive
)

// Why returns the Reason for err.
func Why(err error) Reason {
	switch {
	case err == nil:
		return ReasonOther
	case errors.Is(err, fs.ErrPermission):
		return ReasonDenied
	case errors.Is(err, fs.ErrNotExist):
		return ReasonNotFound
	case notReady(err):
		return ReasonNotReady
	}
	return ReasonOther
}

// LinkTarget returns where a link points, or "" if it cannot be read.
// Reading the target does not follow it.
func LinkTarget(path string) string {
	t, err := os.Readlink(longPath(path))
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(t, `\??\`)
}

// Match reports whether name passes a quick filter. The filter is
// case-insensitive; "*" and "?" are wildcards (then the whole name must
// match); without wildcards it is a plain "contains". Several filters can be
// given separated by ";" – any of them may match. An empty filter matches all.
func Match(name, filter string) bool {
	filter = strings.TrimSpace(filter)
	if filter == "" {
		return true
	}
	n := strings.ToLower(name)
	for _, f := range strings.Split(strings.ToLower(filter), ";") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		if strings.ContainsAny(f, "*?") {
			if ok, err := path.Match(f, n); err == nil && ok {
				return true
			}
			continue
		}
		if strings.Contains(n, f) {
			return true
		}
	}
	return false
}

// SortKey says how a pane is sorted. Folders always stay above files.
type SortKey int

const (
	ByName SortKey = iota
	ByExt
	BySize
	ByDate
)

// SortBy orders entries like Sort (".." first, folders, then files) and
// within each group by key; desc reverses the key order. Ties fall back to
// the natural name order.
func SortBy(es []Entry, key SortKey, desc bool) {
	rank := func(e Entry) int {
		switch {
		case e.Kind == Up:
			return 0
		case e.Kind == Drive:
			return 1
		case e.IsContainer():
			return 2
		}
		return 3
	}
	ext := func(n string) string {
		if i := strings.LastIndexByte(n, '.'); i > 0 {
			return strings.ToLower(n[i+1:])
		}
		return ""
	}
	sort.SliceStable(es, func(i, j int) bool {
		a, b := es[i], es[j]
		if ra, rb := rank(a), rank(b); ra != rb {
			return ra < rb
		}
		c := 0
		switch key {
		case ByExt:
			c = strings.Compare(ext(a.Name), ext(b.Name))
		case BySize:
			switch {
			case a.Size < b.Size:
				c = -1
			case a.Size > b.Size:
				c = 1
			}
		case ByDate:
			switch {
			case a.Mod.Before(b.Mod):
				c = -1
			case a.Mod.After(b.Mod):
				c = 1
			}
		}
		if c == 0 {
			if naturalLess(a.Name, b.Name) {
				c = -1
			} else if naturalLess(b.Name, a.Name) {
				c = 1
			}
		}
		if desc {
			return c > 0
		}
		return c < 0
	})
}
