package ops

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestDeletePermanentKeepsLinkTargets(t *testing.T) {
	src, _ := tree(t)
	outside := filepath.Join(filepath.Dir(src), "outside")
	os.Mkdir(outside, 0o777)
	os.WriteFile(filepath.Join(outside, "keep"), []byte("K"), 0o666)
	if runtime.GOOS == "windows" {
		if out, err := mklinkJ(filepath.Join(src, "dir", "junc"), outside); err != nil {
			t.Fatal(err, out)
		}
	} else if err := os.Symlink(outside, filepath.Join(src, "dir", "junc")); err != nil {
		t.Fatal(err)
	}
	p := PlanDelete(src, []string{"a.txt", "dir"})
	r, err := DeletePermanent(context.Background(), p, nil)
	if err != nil || len(r.Errors) > 0 {
		t.Fatal(err, r.Errors)
	}
	if r.Files != 3 || r.Dirs != 2 || r.Links != 1 {
		t.Fatalf("%+v", r)
	}
	if _, err := os.Lstat(filepath.Join(src, "dir")); !os.IsNotExist(err) {
		t.Fatal("folder still there")
	}
	if b, err := os.ReadFile(filepath.Join(outside, "keep")); err != nil || string(b) != "K" {
		t.Fatal("LINK TARGET DAMAGED", err)
	}
}

func TestDeletePermanentCancel(t *testing.T) {
	src, _ := tree(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := DeletePermanent(ctx, PlanDelete(src, []string{"dir"}), nil)
	if !errors.Is(err, ErrCancelled) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(src, "dir", "b.bin")); err != nil {
		t.Fatal("deleted after cancel")
	}
}
