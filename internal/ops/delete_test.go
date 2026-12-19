package ops

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPlanDelete(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "a.txt"), make([]byte, 100), 0o666)
	os.MkdirAll(filepath.Join(d, "dir", "sub"), 0o777)
	os.WriteFile(filepath.Join(d, "dir", "b"), make([]byte, 10), 0o666)
	os.WriteFile(filepath.Join(d, "dir", "sub", "c"), make([]byte, 1), 0o666)
	// a link inside the folder to somewhere big: must not be counted into
	big := filepath.Join(d, "big")
	os.Mkdir(big, 0o777)
	os.WriteFile(filepath.Join(big, "x"), make([]byte, 5000), 0o666)
	linked := os.Symlink(big, filepath.Join(d, "dir", "lnk")) == nil

	p := PlanDelete(d, []string{"a.txt", "dir"})
	if p.Files != 3 || p.Dirs != 2 || p.Bytes != 111 {
		t.Fatalf("got files=%d dirs=%d bytes=%d", p.Files, p.Dirs, p.Bytes)
	}
	if linked && p.Links != 1 {
		t.Fatalf("links=%d, want 1", p.Links)
	}
	if len(p.Paths) != 2 || p.Partial || len(p.TooLong) != 0 {
		t.Fatalf("plan %+v", p)
	}
	// Planning changed nothing.
	if _, err := os.Stat(filepath.Join(d, "dir", "sub", "c")); err != nil {
		t.Fatal("plan changed files")
	}
}

func TestRecycleWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows only")
	}
	d := t.TempDir()
	f := filepath.Join(d, "recycle-me.txt")
	os.WriteFile(f, []byte("x"), 0o666)
	if !HasRecycleBin(f) {
		t.Skip("no Recycle Bin on the test drive")
	}
	if err := Recycle(0, PlanDelete(d, []string{"recycle-me.txt"})); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(f); !os.IsNotExist(err) {
		t.Fatal("file still there")
	}
}

// The most important test: recycling a junction removes the junction only.
func TestRecycleJunctionKeepsTarget(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows only")
	}
	d := t.TempDir()
	target := filepath.Join(d, "target")
	os.Mkdir(target, 0o777)
	keep := filepath.Join(target, "keep.txt")
	os.WriteFile(keep, []byte("keep"), 0o666)
	j := filepath.Join(d, "junc")
	if out, err := mklinkJ(j, target); err != nil {
		t.Skip("mklink /J failed:", err, out)
	}
	if !HasRecycleBin(j) {
		t.Skip("no Recycle Bin on the test drive")
	}
	p := PlanDelete(d, []string{"junc"})
	if p.Links != 1 || p.Files != 0 {
		t.Fatalf("junction planned as %+v", p)
	}
	if err := Recycle(0, p); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(j); !os.IsNotExist(err) {
		t.Fatal("junction still there")
	}
	if b, err := os.ReadFile(keep); err != nil || string(b) != "keep" {
		t.Fatalf("TARGET DAMAGED: %v", err)
	}
}
