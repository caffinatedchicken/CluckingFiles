package ops

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestMoveSameDrive(t *testing.T) {
	src, dst := tree(t)
	p, err := PlanCopy(src, dst, []string{"a.txt", "dir"})
	if err != nil {
		t.Fatal(err)
	}
	r, err := Move(context.Background(), p, ConflictSkip, nil)
	if err != nil || len(r.Errors) > 0 {
		t.Fatal(err, r.Errors)
	}
	if r.Renamed != 2 || r.Copied != 0 {
		t.Fatalf("same drive should rename, not copy: %+v", r)
	}
	if _, err := os.Lstat(filepath.Join(src, "a.txt")); !os.IsNotExist(err) {
		t.Fatal("source still there")
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "dir", "sub", "c")); string(b) != "C" {
		t.Fatal("tree not moved")
	}
}

func TestMoveConflictNeverOverwrites(t *testing.T) {
	src, dst := tree(t)
	os.WriteFile(filepath.Join(dst, "a.txt"), []byte("EXISTING"), 0o666)
	p, _ := PlanCopy(src, dst, []string{"a.txt"})
	r, _ := Move(context.Background(), p, ConflictSkip, nil)
	if len(r.Skipped) != 1 {
		t.Fatalf("%+v", r)
	}
	if b, _ := os.ReadFile(filepath.Join(src, "a.txt")); string(b) != "AAA" {
		t.Fatal("skipped source changed")
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a.txt")); string(b) != "EXISTING" {
		t.Fatal("existing changed")
	}
	r, _ = Move(context.Background(), p, ConflictKeepBoth, nil)
	if b, _ := os.ReadFile(filepath.Join(dst, "a (2).txt")); string(b) != "AAA" || r.Renamed != 1 {
		t.Fatalf("keep both: %+v", r)
	}
}

// The cross-drive path is exercised directly (a test machine has one drive).
func TestMoveAcross(t *testing.T) {
	src, dst := tree(t)
	outside := filepath.Join(filepath.Dir(src), "outside")
	os.Mkdir(outside, 0o777)
	os.WriteFile(filepath.Join(outside, "keep"), []byte("K"), 0o666)
	linked := os.Symlink(outside, filepath.Join(src, "dir", "lnk")) == nil

	var r MoveResult
	var prog Progress
	if err := moveAcross(context.Background(), filepath.Join(src, "dir"), filepath.Join(dst, "dir"), &r, &prog); err != nil {
		t.Fatal(err)
	}
	if len(r.Errors) > 0 || r.Copied != 2 {
		t.Fatalf("%+v", r)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "dir", "b.bin")); !bytes.Equal(b, bytes.Repeat([]byte{7}, 3<<20)) {
		t.Fatal("content")
	}
	if _, err := os.Lstat(filepath.Join(src, "dir", "b.bin")); !os.IsNotExist(err) {
		t.Fatal("source file not removed after copy")
	}
	if linked {
		// the link stays at the source, so the source folder stays too
		if len(r.LinksSkipped) != 1 || len(r.SourceLeft) != 1 {
			t.Fatalf("link handling: %+v", r)
		}
		if _, err := os.Lstat(filepath.Join(src, "dir", "lnk")); err != nil {
			t.Fatal("link vanished")
		}
		if b, _ := os.ReadFile(filepath.Join(outside, "keep")); string(b) != "K" {
			t.Fatal("LINK TARGET DAMAGED")
		}
	} else if _, err := os.Lstat(filepath.Join(src, "dir")); !os.IsNotExist(err) {
		t.Fatal("empty source folder not removed")
	}
	noParts(t, dst)
}

func TestMoveAcrossCancelKeepsSource(t *testing.T) {
	src, dst := tree(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var r MoveResult
	err := moveAcross(ctx, filepath.Join(src, "dir"), filepath.Join(dst, "dir"), &r, nil)
	if !errors.Is(err, ErrCancelled) {
		t.Fatalf("got %v", err)
	}
	if _, err := os.Stat(filepath.Join(src, "dir", "b.bin")); err != nil {
		t.Fatal("source lost on cancel")
	}
	noParts(t, dst)
}
