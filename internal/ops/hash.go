package ops

import (
	"bufio"
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Sums holds the checksums of one file. MD5 and SHA-1 are only for
// comparing with old checksum files – they are not safe against tampering.
type Sums struct {
	SHA256, SHA1, MD5 string
}

// HashFile reads the file once and computes SHA-256, SHA-1 and MD5. Links
// are not followed (a link is not a file to checksum).
func HashFile(ctx context.Context, path string, prog *Progress) (Sums, error) {
	fi, err := os.Lstat(long(path))
	if err != nil {
		return Sums{}, err
	}
	if isLinkMode(fi) || fi.IsDir() {
		return Sums{}, errors.New("not a regular file")
	}
	f, err := os.Open(long(path))
	if err != nil {
		return Sums{}, err
	}
	defer f.Close()
	if prog != nil {
		prog.Current.Store(fi.Name())
	}
	h256, h1, h5 := sha256.New(), sha1.New(), md5.New()
	w := io.MultiWriter(h256, h1, h5)
	buf := make([]byte, 1<<20)
	for {
		if ctx.Err() != nil {
			return Sums{}, ErrCancelled
		}
		n, rerr := f.Read(buf)
		if n > 0 {
			w.Write(buf[:n])
			if prog != nil {
				prog.Bytes.Add(int64(n))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return Sums{}, rerr
		}
	}
	if prog != nil {
		prog.Files.Add(1)
	}
	return Sums{hexOf(h256), hexOf(h1), hexOf(h5)}, nil
}

func hexOf(h hash.Hash) string { return hex.EncodeToString(h.Sum(nil)) }

// Get returns the checksum for an algorithm name ("sha256", "sha1", "md5").
func (s Sums) Get(algo string) string {
	switch algo {
	case "sha256":
		return s.SHA256
	case "sha1":
		return s.SHA1
	case "md5":
		return s.MD5
	}
	return ""
}

// SumEntry is one line of a checksum file.
type SumEntry struct {
	Algo     string // "sha256", "sha1" or "md5"
	Expected string // lower-case hex
	Name     string // as written in the file ("" = the file the checksum file is named after)
}

// IsSumFile tells whether a file name looks like a checksum file.
func IsSumFile(name string) bool {
	l := strings.ToLower(name)
	for _, e := range []string{".sha256", ".sha256sum", ".sha1", ".sha1sum", ".md5", ".md5sum"} {
		if strings.HasSuffix(l, e) {
			return true
		}
	}
	return l == "sha256sums" || l == "sha1sums" || l == "md5sums" || strings.HasSuffix(l, "sums.txt")
}

func algoForHex(h string) string {
	switch len(h) {
	case 64:
		return "sha256"
	case 40:
		return "sha1"
	case 32:
		return "md5"
	}
	return ""
}

func isHex(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// ParseSumFile reads the common checksum formats:
//
//	<hex>  name        (GNU coreutils, also "<hex> *name" for binary mode)
//	SHA256 (name) = <hex>   (BSD style; also SHA1, MD5)
//	<hex>              (only the hash; it belongs to the file the checksum file is named after)
//
// Lines it does not understand are counted in bad, never guessed.
func ParseSumFile(r io.Reader) (entries []SumEntry, bad int, err error) {
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 64*1024), 1<<20)
	for s.Scan() {
		l := strings.TrimSpace(strings.TrimPrefix(s.Text(), "\ufeff"))
		if l == "" || strings.HasPrefix(l, "#") || strings.HasPrefix(l, ";") {
			continue
		}
		// BSD: ALGO (name) = hex
		if i := strings.Index(l, " ("); i > 0 && strings.Contains(l, ") = ") {
			algo := strings.ToLower(strings.ReplaceAll(l[:i], "-", ""))
			j := strings.LastIndex(l, ") = ")
			hx := strings.ToLower(strings.TrimSpace(l[j+4:]))
			if (algo == "sha256" || algo == "sha1" || algo == "md5") && isHex(hx) && algoForHex(hx) == algo {
				entries = append(entries, SumEntry{algo, hx, l[i+2 : j]})
				continue
			}
		}
		f := strings.Fields(l)
		hx := strings.ToLower(f[0])
		algo := algoForHex(hx)
		if algo == "" || !isHex(hx) {
			bad++
			continue
		}
		if len(f) == 1 {
			entries = append(entries, SumEntry{algo, hx, ""})
			continue
		}
		name := strings.TrimSpace(l[len(f[0]):])
		name = strings.TrimPrefix(name, "*")
		entries = append(entries, SumEntry{algo, hx, name})
	}
	return entries, bad, s.Err()
}

// VerifyStatus is the result for one file.
type VerifyStatus int

const (
	VerifyOK VerifyStatus = iota
	VerifyMismatch
	VerifyMissing
	VerifySkipped // e.g. an absolute path or one leaving the folder
	VerifyError
)

// VerifyResult is one checked file.
type VerifyResult struct {
	Name   string
	Algo   string
	Status VerifyStatus
	Detail string
}

// TargetOf returns the file a bare-hash checksum file belongs to
// ("app.exe.sha256" → "app.exe").
func TargetOf(sumName string) string {
	ext := filepath.Ext(sumName)
	return strings.TrimSuffix(sumName, ext)
}

// VerifySumFile checks every file listed in the checksum file. Names are
// taken relative to the checksum file's folder; absolute names and names
// that leave that folder are skipped and reported, never followed.
func VerifySumFile(ctx context.Context, sumPath string, prog *Progress) ([]VerifyResult, int, error) {
	f, err := os.Open(long(sumPath))
	if err != nil {
		return nil, 0, err
	}
	entries, bad, err := ParseSumFile(f)
	f.Close()
	if err != nil {
		return nil, bad, err
	}
	dir := filepath.Dir(sumPath)
	var out []VerifyResult
	for _, e := range entries {
		if ctx.Err() != nil {
			return out, bad, ErrCancelled
		}
		name := e.Name
		if name == "" {
			name = TargetOf(filepath.Base(sumPath))
		}
		clean := filepath.Clean(filepath.FromSlash(strings.ReplaceAll(name, `\`, "/")))
		if filepath.IsAbs(clean) || filepath.VolumeName(clean) != "" || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
			out = append(out, VerifyResult{name, e.Algo, VerifySkipped, "path outside the checksum file's folder"})
			continue
		}
		sums, err := HashFile(ctx, filepath.Join(dir, clean), prog)
		switch {
		case errors.Is(err, ErrCancelled):
			return out, bad, err
		case errors.Is(err, os.ErrNotExist):
			out = append(out, VerifyResult{name, e.Algo, VerifyMissing, ""})
		case err != nil:
			out = append(out, VerifyResult{name, e.Algo, VerifyError, err.Error()})
		case sums.Get(e.Algo) == e.Expected:
			out = append(out, VerifyResult{name, e.Algo, VerifyOK, ""})
		default:
			out = append(out, VerifyResult{name, e.Algo, VerifyMismatch, fmt.Sprintf("expected %s, got %s", e.Expected, sums.Get(e.Algo))})
		}
	}
	return out, bad, nil
}

// WriteSumFile writes "hex *name" lines (SHA-256) to a new file. It never
// overwrites: an existing file gives ErrExists.
func WriteSumFile(path string, names []string, sums []Sums) error {
	f, err := os.OpenFile(long(path), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return ErrExists
		}
		return err
	}
	w := bufio.NewWriter(f)
	for i, n := range names {
		fmt.Fprintf(w, "%s *%s\n", sums[i].SHA256, n)
	}
	if err := w.Flush(); err != nil {
		f.Close()
		os.Remove(long(path))
		return err
	}
	return f.Close()
}
