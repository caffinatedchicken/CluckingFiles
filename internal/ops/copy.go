package ops

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync/atomic"
)

// Conflict says what to do when a top-level item already exists at the
// destination. Overwriting is deliberately not offered yet.
type Conflict int

const (
	ConflictSkip     Conflict = iota // leave the existing item alone, do not copy this one
	ConflictKeepBoth                 // copy as "name (2).ext"
)

// ErrIntoItself: a folder cannot be copied into itself or into a folder inside it.
var ErrIntoItself = errors.New("cannot copy a folder into itself")

// ErrCancelled: the user pressed Esc. Every file that was finished is
// complete; the file in progress was removed (no half files are left).
var ErrCancelled = errors.New("cancelled")

// CopyPlan is shown before copying. Building it changes nothing.
type CopyPlan struct {
	SrcDir, DstDir string
	Names          []string
	Files, Dirs    int
	Links          int // links are not copied in this version; they are skipped and counted
	Bytes          int64
	Partial        bool
	Conflicts      []string // top-level names that already exist in DstDir
}

// PlanCopy counts what copying names from srcDir to dstDir involves.
func PlanCopy(srcDir, dstDir string, names []string) (CopyPlan, error) {
	p := CopyPlan{SrcDir: srcDir, DstDir: dstDir, Names: names}
	if fi, err := os.Stat(long(dstDir)); err != nil {
		return p, err
	} else if !fi.IsDir() {
		return p, fmt.Errorf("%s is not a folder", dstDir)
	}
	dp := DeletePlan{}
	seen := 0
	for _, n := range names {
		src := join(srcDir, n)
		if within(dstDir, src) {
			return p, ErrIntoItself
		}
		if _, err := os.Lstat(long(join(dstDir, n))); err == nil {
			p.Conflicts = append(p.Conflicts, n)
		}
		one := PlanDelete(srcDir, []string{n}) // same counting rules: links never entered
		dp.Files += one.Files
		dp.Dirs += one.Dirs
		dp.Links += one.Links
		dp.Bytes += one.Bytes
		dp.Partial = dp.Partial || one.Partial
		seen++
	}
	p.Files, p.Dirs, p.Links, p.Bytes, p.Partial = dp.Files, dp.Dirs, dp.Links, dp.Bytes, dp.Partial
	return p, nil
}

// within reports whether path is dir itself or inside it (case-insensitive,
// as on Windows).
func within(path, dir string) bool {
	a := strings.ToLower(strings.TrimRight(path, `\/`)) + sep
	b := strings.ToLower(strings.TrimRight(dir, `\/`)) + sep
	return strings.HasPrefix(a, b)
}

// Progress is updated while copying and can be read from another goroutine.
type Progress struct {
	Bytes   atomic.Int64
	Files   atomic.Int64
	Current atomic.Value // string: name of the file being copied
}

// CopyResult says exactly what happened.
type CopyResult struct {
	Copied       int      // files copied completely
	Skipped      []string // top-level items skipped because of a conflict
	Renamed      []string // "old → new" for kept-both items
	LinksSkipped []string // links found and not copied
	Errors       []string // items that failed; everything else continued
}

const partSuffix = ".cluckpart"

// Copy copies the planned items. It never overwrites: files are written as
// name.cluckpart and renamed into place without replace only when complete.
// Links are never followed and not copied in this version.
func Copy(ctx context.Context, p CopyPlan, mode Conflict, prog *Progress) (CopyResult, error) {
	var r CopyResult
	for _, n := range p.Names {
		dstName := n
		if _, err := os.Lstat(long(join(p.DstDir, n))); err == nil {
			if mode == ConflictSkip {
				r.Skipped = append(r.Skipped, n)
				continue
			}
			dstName = uniqueName(p.DstDir, n)
			r.Renamed = append(r.Renamed, n+" → "+dstName)
		}
		if err := copyItem(ctx, join(p.SrcDir, n), join(p.DstDir, dstName), &r, prog); err != nil {
			if errors.Is(err, ErrCancelled) {
				return r, err
			}
			r.Errors = append(r.Errors, n+": "+err.Error())
		}
	}
	return r, nil
}

func copyItem(ctx context.Context, src, dst string, r *CopyResult, prog *Progress) error {
	if ctx.Err() != nil {
		return ErrCancelled
	}
	fi, err := os.Lstat(long(src))
	if err != nil {
		return err
	}
	switch {
	case isLinkMode(fi):
		r.LinksSkipped = append(r.LinksSkipped, src)
		return nil
	case fi.IsDir():
		if err := os.Mkdir(long(dst), 0o777); err != nil {
			return err
		}
		des, err := os.ReadDir(long(src))
		if err != nil {
			return err
		}
		for _, de := range des {
			if err := copyItem(ctx, join(src, de.Name()), join(dst, de.Name()), r, prog); err != nil {
				if errors.Is(err, ErrCancelled) {
					return err
				}
				r.Errors = append(r.Errors, join(src, de.Name())+": "+err.Error())
			}
		}
		os.Chtimes(long(dst), fi.ModTime(), fi.ModTime())
		return nil
	default:
		if err := copyFile(ctx, src, dst, fi, prog); err != nil {
			return err
		}
		r.Copied++
		return nil
	}
}

func copyFile(ctx context.Context, src, dst string, fi os.FileInfo, prog *Progress) (err error) {
	if prog != nil {
		prog.Current.Store(fi.Name())
	}
	in, err := os.Open(long(src))
	if err != nil {
		return err
	}
	defer in.Close()
	part := dst + partSuffix
	out, err := os.OpenFile(long(part), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return fmt.Errorf("a leftover %s is in the way – remove it first", part)
		}
		return err
	}
	done := false
	defer func() {
		if !done {
			out.Close()
			os.Remove(long(part)) // never leave a half file
		}
	}()
	buf := make([]byte, 1<<20)
	for {
		if ctx.Err() != nil {
			return ErrCancelled
		}
		n, rerr := in.Read(buf)
		if n > 0 {
			if _, werr := out.Write(buf[:n]); werr != nil {
				return werr
			}
			if prog != nil {
				prog.Bytes.Add(int64(n))
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if err := out.Close(); err != nil {
		return err
	}
	if st, err := os.Stat(long(part)); err != nil || st.Size() != fi.Size() {
		return fmt.Errorf("size check failed after copy")
	}
	os.Chtimes(long(part), fi.ModTime(), fi.ModTime())
	if err := renameNoReplace(long(part), long(dst), false); err != nil {
		return err
	}
	done = true
	if prog != nil {
		prog.Files.Add(1)
	}
	return nil
}

// uniqueName returns "name (2).ext", "name (3).ext" … that does not exist in dir.
func uniqueName(dir, name string) string {
	stem, ext := name, ""
	if i := strings.LastIndexByte(name, '.'); i > 0 {
		stem, ext = name[:i], name[i:]
	}
	for k := 2; ; k++ {
		c := fmt.Sprintf("%s (%d)%s", stem, k, ext)
		if _, err := os.Lstat(long(join(dir, c))); err != nil {
			return c
		}
	}
}
