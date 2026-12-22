package listing

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestParent(t *testing.T) {
	cases := map[string]string{
		`C:\`:                    "",
		`C:\Users`:               `C:\`,
		`C:\Users\x\Desktop`:     `C:\Users\x`,
		`C:\Users\x\Desktop\`:    `C:\Users\x`,
		`\\server\share`:         "",
		`\\server\share\`:        "",
		`\\server\share\music`:   `\\server\share\`,
		`\\server\share\music\a`: `\\server\share\music`,
		"":                       "",
	}
	for in, want := range cases {
		if got := Parent(in); got != want {
			t.Errorf("Parent(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestSortNatural(t *testing.T) {
	es := []Entry{
		{Name: "file10.txt", Kind: File},
		{Name: "B", Kind: Dir},
		{Name: "file2.txt", Kind: File},
		{Name: "..", Kind: Up},
		{Name: "a", Kind: Dir},
		{Name: "link", Kind: Link, LinkTo: true},
		{Name: "File1.txt", Kind: File},
	}
	Sort(es)
	want := []string{"..", "a", "B", "link", "File1.txt", "file2.txt", "file10.txt"}
	for i, w := range want {
		if es[i].Name != w {
			t.Fatalf("position %d: got %q, want %q (all: %v)", i, es[i].Name, w, es)
		}
	}
}

func TestFormatSize(t *testing.T) {
	for n, want := range map[int64]string{-1: "", 0: "0 B", 1023: "1023 B", 1024: "1.0 KB", 1536: "1.5 KB", 10 << 20: "10 MB", 5 << 30: "5.0 GB"} {
		if got := FormatSize(n); got != want {
			t.Errorf("FormatSize(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestIsProgram(t *testing.T) {
	for name, want := range map[string]bool{"setup.EXE": true, "run.bat": true, "x.ps1": true, "song.flac": false, "readme": false, "a.txt.lnk": true} {
		if IsProgram(name) != want {
			t.Errorf("IsProgram(%q) != %v", name, want)
		}
	}
}

func TestVisibleSpoofing(t *testing.T) {
	// "harmless\u202Etxt.exe" displays as "harmlessexe.txt" without care.
	if got := Visible("harmless\u202Etxt.exe"); got == "harmless\u202Etxt.exe" {
		t.Fatalf("RLO not made visible: %q", got)
	}
	if got := Visible("name. "); got != "name··" {
		t.Fatalf("trailing dot/space not shown: %q", got)
	}
	if got := Visible("normal.txt"); got != "normal.txt" {
		t.Fatalf("normal name changed: %q", got)
	}
}

func TestReadDoesNotFollowLinks(t *testing.T) {
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "real"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "f.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "real"), filepath.Join(dir, "lnk")); err != nil {
		t.Skip("symlinks not available:", err)
	}
	es, err := Read(dir)
	if err != nil {
		t.Fatal(err)
	}
	kinds := map[string]Kind{}
	for _, e := range es {
		kinds[e.Name] = e.Kind
	}
	if kinds[".."] != Up || kinds["real"] != Dir || kinds["f.txt"] != File || kinds["lnk"] != Link {
		t.Fatalf("kinds: %v", kinds)
	}
	for _, e := range es {
		if e.Name == "lnk" && !e.LinkTo {
			t.Fatal("folder link not recognised as navigable")
		}
		if e.Name == "f.txt" && e.Size != 2 {
			t.Fatalf("size %d", e.Size)
		}
	}
}

func TestWhy(t *testing.T) {
	if Why(fs.ErrPermission) != ReasonDenied || Why(fmt.Errorf("open x: %w", fs.ErrNotExist)) != ReasonNotFound || Why(errors.New("odd")) != ReasonOther {
		t.Fatal("reasons wrong")
	}
	_, err := Read(filepath.Join(t.TempDir(), "missing"))
	if Why(err) != ReasonNotFound {
		t.Fatalf("missing folder: %v", err)
	}
}

func TestLinkTarget(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink("target-folder", filepath.Join(dir, "l")); err != nil {
		t.Skip("symlinks not available:", err)
	}
	if got := LinkTarget(filepath.Join(dir, "l")); got != "target-folder" {
		t.Fatalf("got %q", got)
	}
	if LinkTarget(filepath.Join(dir, "none")) != "" {
		t.Fatal("non-link should give empty target")
	}
}

func TestMatch(t *testing.T) {
	cases := []struct {
		name, f string
		want    bool
	}{
		{"Photo.JPG", "", true},
		{"Photo.JPG", "photo", true},
		{"Photo.JPG", "*.jpg", true},
		{"Photo.JPG", "*.png", false},
		{"Photo.JPG", "*.png;*.jpg", true},
		{"report 2026.txt", "2026", true},
		{"a.txt", "?.txt", true},
		{"ab.txt", "?.txt", false},
		{"Høne.mp3", "høne", true},
		{"x", "[", false},
	}
	for _, c := range cases {
		if got := Match(c.name, c.f); got != c.want {
			t.Errorf("Match(%q, %q) = %v", c.name, c.f, got)
		}
	}
}
