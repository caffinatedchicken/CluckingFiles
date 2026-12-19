package ops

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func tree(t *testing.T) (src, dst string) {
	root := t.TempDir()
	src, dst = filepath.Join(root, "src"), filepath.Join(root, "dst")
	os.MkdirAll(filepath.Join(src, "dir", "sub"), 0o777)
	os.Mkdir(dst, 0o777)
	os.WriteFile(filepath.Join(src, "a.txt"), []byte("AAA"), 0o666)
	os.WriteFile(filepath.Join(src, "dir", "b.bin"), bytes.Repeat([]byte{7}, 3<<20), 0o666)
	os.WriteFile(filepath.Join(src, "dir", "sub", "c"), []byte("C"), 0o666)
	old := time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC)
	os.Chtimes(filepath.Join(src, "a.txt"), old, old)
	return
}

func TestCopyBasic(t *testing.T) {
	src, dst := tree(t)
	p, err := PlanCopy(src, dst, []string{"a.txt", "dir"})
	if err != nil {
		t.Fatal(err)
	}
	if p.Files != 3 || p.Dirs != 2 || len(p.Conflicts) != 0 {
		t.Fatalf("plan %+v", p)
	}
	var prog Progress
	r, err := Copy(context.Background(), p, ConflictSkip, &prog)
	if err != nil || len(r.Errors) > 0 {
		t.Fatal(err, r.Errors)
	}
	if r.Copied != 3 || prog.Files.Load() != 3 || prog.Bytes.Load() != 3+3<<20+1 {
		t.Fatalf("result %+v bytes %d", r, prog.Bytes.Load())
	}
	b, _ := os.ReadFile(filepath.Join(dst, "dir", "b.bin"))
	if !bytes.Equal(b, bytes.Repeat([]byte{7}, 3<<20)) {
		t.Fatal("content differs")
	}
	fi, _ := os.Stat(filepath.Join(dst, "a.txt"))
	if fi.ModTime().Year() != 2020 {
		t.Fatal("modification time not kept")
	}
	if b, _ := os.ReadFile(filepath.Join(src, "a.txt")); string(b) != "AAA" {
		t.Fatal("source changed")
	}
	noParts(t, dst)
}

func TestCopyConflicts(t *testing.T) {
	src, dst := tree(t)
	os.WriteFile(filepath.Join(dst, "a.txt"), []byte("EXISTING"), 0o666)
	p, _ := PlanCopy(src, dst, []string{"a.txt"})
	if len(p.Conflicts) != 1 {
		t.Fatal("conflict not found")
	}
	r, _ := Copy(context.Background(), p, ConflictSkip, nil)
	if len(r.Skipped) != 1 || r.Copied != 0 {
		t.Fatalf("skip: %+v", r)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a.txt")); string(b) != "EXISTING" {
		t.Fatal("existing file changed")
	}
	r, _ = Copy(context.Background(), p, ConflictKeepBoth, nil)
	if r.Copied != 1 || len(r.Renamed) != 1 {
		t.Fatalf("keep both: %+v", r)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a (2).txt")); string(b) != "AAA" {
		t.Fatal("copy not written as a (2).txt")
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a.txt")); string(b) != "EXISTING" {
		t.Fatal("existing file changed")
	}
	Copy(context.Background(), p, ConflictKeepBoth, nil)
	if _, err := os.Stat(filepath.Join(dst, "a (3).txt")); err != nil {
		t.Fatal("third copy not a (3).txt")
	}
}

func TestCopyIntoItself(t *testing.T) {
	src, _ := tree(t)
	if _, err := PlanCopy(src, filepath.Join(src, "dir", "sub"), []string{"dir"}); !errors.Is(err, ErrIntoItself) {
		t.Fatalf("got %v", err)
	}
	if _, err := PlanCopy(src, filepath.Join(src, "DIR"), []string{"dir"}); !errors.Is(err, ErrIntoItself) && err == nil {
		t.Fatal("case-different self copy accepted")
	}
}

func TestCopyCancelLeavesNoHalfFile(t *testing.T) {
	src, dst := tree(t)
	p, _ := PlanCopy(src, dst, []string{"dir"})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := Copy(ctx, p, ConflictSkip, nil)
	if !errors.Is(err, ErrCancelled) {
		t.Fatalf("got %v", err)
	}
	noParts(t, dst)
	// cancel in the middle of the big file
	ctx, cancel = context.WithCancel(context.Background())
	var prog Progress
	go func() {
		for prog.Bytes.Load() == 0 {
			time.Sleep(time.Millisecond)
		}
		cancel()
	}()
	os.RemoveAll(dst)
	os.Mkdir(dst, 0o777)
	big := filepath.Join(src, "big")
	os.WriteFile(big, bytes.Repeat([]byte{1}, 64<<20), 0o666)
	p, _ = PlanCopy(src, dst, []string{"big"})
	_, err = Copy(ctx, p, ConflictSkip, &prog)
	if !errors.Is(err, ErrCancelled) {
		t.Skip("copy finished before cancel (fast disk):", err)
	}
	if _, err := os.Stat(filepath.Join(dst, "big")); err == nil {
		t.Fatal("half file left under the real name")
	}
	noParts(t, dst)
}

func TestCopySkipsLinks(t *testing.T) {
	src, dst := tree(t)
	outside := filepath.Join(filepath.Dir(src), "outside")
	os.Mkdir(outside, 0o777)
	os.WriteFile(filepath.Join(outside, "secret"), []byte("S"), 0o666)
	if err := os.Symlink(outside, filepath.Join(src, "dir", "lnk")); err != nil {
		t.Skip(err)
	}
	p, _ := PlanCopy(src, dst, []string{"dir"})
	r, err := Copy(context.Background(), p, ConflictSkip, nil)
	if err != nil || len(r.LinksSkipped) != 1 {
		t.Fatalf("%v %+v", err, r)
	}
	if _, err := os.Lstat(filepath.Join(dst, "dir", "lnk")); err == nil {
		t.Fatal("link copied")
	}
}

func TestLeftoverPartIsNotOverwritten(t *testing.T) {
	src, dst := tree(t)
	os.WriteFile(filepath.Join(dst, "a.txt"+partSuffix), []byte("someone's"), 0o666)
	p, _ := PlanCopy(src, dst, []string{"a.txt"})
	r, _ := Copy(context.Background(), p, ConflictSkip, nil)
	if len(r.Errors) != 1 || !strings.Contains(r.Errors[0], "leftover") {
		t.Fatalf("%+v", r)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a.txt"+partSuffix)); string(b) != "someone's" {
		t.Fatal("leftover changed")
	}
}

func noParts(t *testing.T, dir string) {
	t.Helper()
	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if strings.HasSuffix(p, partSuffix) {
			t.Fatalf("half file left: %s", p)
		}
		return nil
	})
}
