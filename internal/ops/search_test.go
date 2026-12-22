package ops

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestParseQuery(t *testing.T) {
	c, err := ParseQuery(`*.mp4 wicca >100MB <2gb efter:2026-01-01 før:2026-06-01 tekst:"Hekate rite"`)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Names) != 2 || c.Names[0] != "*.mp4" || c.Names[1] != "wicca" || c.MinSize != 100<<20 || c.MaxSize != 2<<30 || c.Text != "Hekate rite" {
		t.Fatalf("%+v", c)
	}
	if c.After.Format("2006-01-02") != "2026-01-01" || c.Before.Format("2006-01-02") != "2026-06-01" {
		t.Fatalf("%+v", c)
	}
	if _, err := ParseQuery(">lots"); err == nil {
		t.Fatal("bad size accepted")
	}
	if _, err := ParseQuery("after:yesterday"); err == nil {
		t.Fatal("bad date accepted")
	}
	if c, _ := ParseQuery("text:hi after:22-12-2026 >1.5k"); c.Text != "hi" || c.MinSize != 1536 || c.After.Day() != 22 {
		t.Fatalf("%+v", c)
	}
}

func searchTree(t *testing.T) string {
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "books", "wicca"), 0o777)
	os.WriteFile(filepath.Join(d, "books", "Wicca Magic.epub"), make([]byte, 2000), 0o666)
	os.WriteFile(filepath.Join(d, "books", "wicca", "notes.txt"), []byte("A note about Hekate and the moon"), 0o666)
	big := append(bytes.Repeat([]byte("x"), (1<<20)-3), []byte("HØNE")...) // match across a chunk border
	os.WriteFile(filepath.Join(d, "big.txt"), big, 0o666)
	old := time.Date(2020, 1, 1, 0, 0, 0, 0, time.Local)
	os.Chtimes(filepath.Join(d, "books", "Wicca Magic.epub"), old, old)
	return d
}

func run(t *testing.T, root, q string) []Result {
	c, err := ParseQuery(q)
	if err != nil {
		t.Fatal(err)
	}
	var out []Result
	if _, err := Search(context.Background(), root, c, func(r Result) { out = append(out, r) }, nil); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSearch(t *testing.T) {
	d := searchTree(t)
	if r := run(t, d, "wicca"); len(r) != 2 { // the epub and the folder
		t.Fatalf("name: %+v", r)
	}
	if r := run(t, d, "*.epub, wicca"); len(r) != 1 { // AND, trailing comma ignored
		t.Fatalf("and: %+v", r)
	}
	if r := run(t, d, "*.epub;*.txt wicca"); len(r) != 1 { // notes.txt has no "wicca" in its name
		t.Fatalf("or inside a term: %+v", r)
	}
	if r := run(t, d, "*.epub;*.txt"); len(r) != 3 {
		t.Fatalf("or: %+v", r)
	}
	if r := run(t, d, "*.epub >1KB"); len(r) != 1 {
		t.Fatalf("size: %+v", r)
	}
	if r := run(t, d, "*.epub >1MB"); len(r) != 0 {
		t.Fatalf("size max: %+v", r)
	}
	if r := run(t, d, "efter:2021-01-01 *.epub"); len(r) != 0 {
		t.Fatalf("date: %+v", r)
	}
	if r := run(t, d, `tekst:"hekate"`); len(r) != 1 || filepath.Base(r[0].Rel) != "notes.txt" {
		t.Fatalf("text: %+v", r)
	}
	if r := run(t, d, `tekst:høne`); len(r) != 1 || r[0].Rel != "big.txt" {
		t.Fatalf("text across chunk border / æøå: %+v", r)
	}
}

func TestSearchNeverFollowsLinks(t *testing.T) {
	d := searchTree(t)
	outside := filepath.Join(filepath.Dir(d), "outside-"+filepath.Base(d))
	os.Mkdir(outside, 0o777)
	defer os.RemoveAll(outside)
	os.WriteFile(filepath.Join(outside, "secret wicca.txt"), []byte("x"), 0o666)
	if err := os.Symlink(outside, filepath.Join(d, "lnk")); err != nil {
		t.Skip(err)
	}
	for _, r := range run(t, d, "wicca") {
		if filepath.Base(r.Rel) == "secret wicca.txt" {
			t.Fatal("followed a link")
		}
	}
}

func TestSearchCancel(t *testing.T) {
	d := searchTree(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c, _ := ParseQuery("x")
	if _, err := Search(ctx, d, c, func(Result) {}, nil); !errors.Is(err, ErrCancelled) {
		t.Fatal(err)
	}
}
