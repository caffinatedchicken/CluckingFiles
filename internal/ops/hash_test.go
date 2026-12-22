package ops

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestHashFileKnownVectors(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "abc")
	os.WriteFile(p, []byte("abc"), 0o666)
	s, err := HashFile(context.Background(), p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if s.SHA256 != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" ||
		s.SHA1 != "a9993e364706816aba3e25717850c26c9cd0d89d" ||
		s.MD5 != "900150983cd24fb0d6963f7d28e17f72" {
		t.Fatalf("%+v", s)
	}
	os.WriteFile(filepath.Join(d, "empty"), nil, 0o666)
	if s, _ := HashFile(context.Background(), filepath.Join(d, "empty"), nil); s.SHA256 != "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855" {
		t.Fatal("empty file")
	}
}

func TestParseSumFileFormats(t *testing.T) {
	in := "\ufeff# comment\n" +
		"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  abc\n" +
		"A9993E364706816ABA3E25717850C26C9CD0D89D *abc\n" +
		"MD5 (my file.txt) = 900150983cd24fb0d6963f7d28e17f72\n" +
		"SHA256 (x) = ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad\n" +
		"not a checksum line\n" +
		"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad\n"
	e, bad, err := ParseSumFile(strings.NewReader(in))
	if err != nil || bad != 1 || len(e) != 5 {
		t.Fatalf("entries %+v bad %d err %v", e, bad, err)
	}
	if e[0].Algo != "sha256" || e[0].Name != "abc" || e[1].Algo != "sha1" || e[1].Name != "abc" || e[1].Expected[0] != 'a' {
		t.Fatalf("%+v", e[:2])
	}
	if e[2].Algo != "md5" || e[2].Name != "my file.txt" || e[3].Name != "x" || e[4].Name != "" {
		t.Fatalf("%+v", e[2:])
	}
}

func TestVerifySumFile(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, "abc"), []byte("abc"), 0o666)
	os.WriteFile(filepath.Join(d, "bad"), []byte("abd"), 0o666)
	sum := "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  abc\n" +
		"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  bad\n" +
		"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  gone\n" +
		"ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad  ../outside\n"
	p := filepath.Join(d, "SHA256SUMS")
	os.WriteFile(p, []byte(sum), 0o666)
	r, _, err := VerifySumFile(context.Background(), p, nil)
	if err != nil || len(r) != 4 {
		t.Fatal(err, r)
	}
	want := []VerifyStatus{VerifyOK, VerifyMismatch, VerifyMissing, VerifySkipped}
	for i, w := range want {
		if r[i].Status != w {
			t.Errorf("%s: got %d want %d", r[i].Name, r[i].Status, w)
		}
	}
	// bare hash file next to its target
	os.WriteFile(filepath.Join(d, "abc.sha256"), []byte("ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad\n"), 0o666)
	r, _, _ = VerifySumFile(context.Background(), filepath.Join(d, "abc.sha256"), nil)
	if len(r) != 1 || r[0].Status != VerifyOK || r[0].Name != "abc" {
		t.Fatalf("bare: %+v", r)
	}
}

func TestWriteSumFileNeverOverwrites(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "x.sha256")
	if err := WriteSumFile(p, []string{"abc"}, []Sums{{SHA256: "ff"}}); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "ff *abc\n" {
		t.Fatalf("%q", b)
	}
	if err := WriteSumFile(p, []string{"abc"}, []Sums{{SHA256: "00"}}); !errors.Is(err, ErrExists) {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(p); string(b) != "ff *abc\n" {
		t.Fatal("overwritten")
	}
}

func TestHashCancel(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "f")
	os.WriteFile(p, make([]byte, 3<<20), 0o666)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := HashFile(ctx, p, nil); !errors.Is(err, ErrCancelled) {
		t.Fatal(err)
	}
}
