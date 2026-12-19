package ops

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCheckName(t *testing.T) {
	cases := map[string]Problem{
		"Ny mappe": NameOK, "photo.jpg": NameOK, "æøå ÆØÅ": NameOK, ".gitignore": NameOK, "a..b": NameOK,
		"": NameEmpty, "   ": NameEmpty, ".": NameDots, "..": NameDots,
		"a/b": NameBadChar, `a\b`: NameBadChar, "a:b": NameBadChar, "a?": NameBadChar, "a*": NameBadChar,
		"a\x01": NameBadChar, `"x"`: NameBadChar, "a|b": NameBadChar,
		"CON": NameReserved, "nul.txt": NameReserved, "Com1.tar.gz": NameReserved, "LPT9": NameReserved,
		"CON .txt": NameReserved, "COM¹": NameReserved, "CONSOLE": NameOK, "nullable.txt": NameOK,
		"name.": NameTrailing, "name ": NameTrailing,
		"invoice\u202Etxt.exe": NameSpoof, "a\u200Bb": NameSpoof,
		strings.Repeat("x", 255): NameOK, strings.Repeat("x", 256): NameTooLong,
		strings.Repeat("😀", 128): NameTooLong, // 256 UTF-16 units
	}
	for in, want := range cases {
		if got := CheckName(in); got != want {
			t.Errorf("CheckName(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestNewFolder(t *testing.T) {
	d := t.TempDir()
	full, err := NewFolder(d, "Ny mappe")
	if err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(full); err != nil || !fi.IsDir() {
		t.Fatalf("folder not created: %v", err)
	}
	if _, err := NewFolder(d, "Ny mappe"); !errors.Is(err, ErrExists) {
		t.Fatalf("second create: got %v, want ErrExists", err)
	}
	// A file with the same name is never touched.
	os.WriteFile(filepath.Join(d, "f"), []byte("keep"), 0o666)
	if _, err := NewFolder(d, "f"); !errors.Is(err, ErrExists) {
		t.Fatalf("over file: got %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(d, "f")); string(b) != "keep" {
		t.Fatal("file was changed")
	}
	var ne *NameError
	if _, err := NewFolder(d, "NUL"); !errors.As(err, &ne) || ne.Problem != NameReserved {
		t.Fatalf("reserved: got %v", err)
	}
}

func TestRename(t *testing.T) {
	d := t.TempDir()
	w := func(n, s string) { os.WriteFile(filepath.Join(d, n), []byte(s), 0o666) }
	r := func(n string) string { b, _ := os.ReadFile(filepath.Join(d, n)); return string(b) }
	w("a.txt", "A")
	w("b.txt", "B")

	if err := Rename(d, "a.txt", "b.txt"); !errors.Is(err, ErrExists) {
		t.Fatalf("over existing: got %v", err)
	}
	if r("a.txt") != "A" || r("b.txt") != "B" {
		t.Fatal("a file changed after refused rename")
	}
	if err := Rename(d, "a.txt", "c.txt"); err != nil {
		t.Fatal(err)
	}
	if r("c.txt") != "A" {
		t.Fatal("content lost")
	}
	if _, err := os.Lstat(filepath.Join(d, "a.txt")); !os.IsNotExist(err) {
		t.Fatal("old name still there")
	}
	if err := Rename(d, "c.txt", "c.txt"); err != nil {
		t.Fatalf("same name: %v", err)
	}
	if err := Rename(d, "missing", "x"); !os.IsNotExist(err) {
		t.Fatalf("missing source: %v", err)
	}
	if err := Rename(d, "c.txt", "bad?"); err == nil {
		t.Fatal("bad name accepted")
	}
	// Case-only rename.
	if err := Rename(d, "c.txt", "C.TXT"); err != nil {
		t.Fatalf("case-only: %v", err)
	}
	if es, _ := os.ReadDir(d); !hasName(es, "C.TXT") {
		t.Fatalf("case-only rename not applied: %v", names(es))
	}
	// Folders too.
	os.Mkdir(filepath.Join(d, "dir"), 0o777)
	w("dir/inner", "I")
	if err := Rename(d, "dir", "dir2"); err != nil {
		t.Fatal(err)
	}
	if r("dir2/inner") != "I" {
		t.Fatal("folder content lost")
	}
}

// A link is renamed itself; its target is untouched.
func TestRenameLink(t *testing.T) {
	d := t.TempDir()
	target := filepath.Join(d, "target")
	os.Mkdir(target, 0o777)
	os.WriteFile(filepath.Join(target, "f"), []byte("x"), 0o666)
	if err := os.Symlink(target, filepath.Join(d, "lnk")); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks need developer mode or admin on Windows:", err)
		}
		t.Fatal(err)
	}
	if err := Rename(d, "lnk", "lnk2"); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(filepath.Join(d, "lnk2")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link not renamed as link: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "f")); err != nil {
		t.Fatal("target changed")
	}
}

func TestLongPath(t *testing.T) {
	d := t.TempDir()
	p := d
	for len(p) < 300 {
		var err error
		p, err = NewFolder(p, strings.Repeat("l", 40))
		if err != nil {
			t.Fatalf("at %d chars: %v", len(p), err)
		}
	}
	if _, err := NewFolder(p, "x"); err != nil {
		t.Fatal(err)
	}
	if err := Rename(p, "x", "y"); err != nil {
		t.Fatal(err)
	}
}

func hasName(es []os.DirEntry, n string) bool {
	for _, e := range es {
		if e.Name() == n {
			return true
		}
	}
	return false
}

func names(es []os.DirEntry) []string {
	var s []string
	for _, e := range es {
		s = append(s, e.Name())
	}
	return s
}
