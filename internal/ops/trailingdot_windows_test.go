package ops

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// Names that end with a dot or a space can only be reached through the
// verbatim (\\?\) form; the normal Win32 functions strip the last character.
// Found by the M1 torture test (T2) on 0.1.0-alpha.38.
func TestCopyTrailingDot(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	for _, n := range []string{"trailing dot.", "space at end "} {
		if err := os.WriteFile(`\\?\`+filepath.Join(src, n), []byte("egg"), 0o666); err != nil {
			t.Fatal(err)
		}
	}
	p, err := PlanCopy(src, dst, []string{"trailing dot.", "space at end "})
	if err != nil {
		t.Fatal(err)
	}
	r, err := Copy(context.Background(), p, ConflictSkip, nil)
	if err != nil || len(r.Errors) > 0 || r.Copied != 2 {
		t.Fatalf("copy: %v %+v", err, r)
	}
	for _, n := range []string{"trailing dot.", "space at end "} {
		b, err := os.ReadFile(`\\?\` + filepath.Join(dst, n))
		if err != nil || string(b) != "egg" {
			t.Fatalf("%q at target: %v %q", n, err, b)
		}
	}
	noParts(t, dst)
}
