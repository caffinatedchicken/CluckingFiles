package ops

import (
	"context"
	"errors"
	"os"
)

// MoveResult says exactly what happened in a move.
type MoveResult struct {
	CopyResult
	Renamed    int      // top-level items moved in one step (same drive, nothing copied)
	SourceLeft []string // source folders that could not be removed because something stayed (a link, an error)
}

// Move moves the planned items. Same drive: one rename per item (MoveFileExW
// without replace – nothing is copied, nothing can be overwritten). Other
// drive, or when Windows says the rename crosses devices: each file is
// copied exactly like Copy does (.cluckpart, size check, no overwrite) and
// the source file is removed only after its copy is complete. A source
// folder is removed only when it is empty. Links are never followed or
// moved across drives; they stay at the source and are reported.
func Move(ctx context.Context, p CopyPlan, mode Conflict, prog *Progress) (MoveResult, error) {
	var r MoveResult
	for _, n := range p.Names {
		if ctx.Err() != nil {
			return r, ErrCancelled
		}
		dstName := n
		if _, err := os.Lstat(long(join(p.DstDir, n))); err == nil {
			if mode == ConflictSkip {
				r.Skipped = append(r.Skipped, n)
				continue
			}
			dstName = uniqueName(p.DstDir, n)
			r.CopyResult.Renamed = append(r.CopyResult.Renamed, n+" → "+dstName)
		}
		src, dst := join(p.SrcDir, n), join(p.DstDir, dstName)
		err := renameNoReplace(long(src), long(dst), false)
		if err == nil {
			r.Renamed++
			continue
		}
		if !isCrossDevice(err) {
			r.Errors = append(r.Errors, n+": "+err.Error())
			continue
		}
		if err := moveAcross(ctx, src, dst, &r, prog); err != nil {
			if errors.Is(err, ErrCancelled) {
				return r, err
			}
			r.Errors = append(r.Errors, n+": "+err.Error())
		}
	}
	return r, nil
}

func moveAcross(ctx context.Context, src, dst string, r *MoveResult, prog *Progress) error {
	if ctx.Err() != nil {
		return ErrCancelled
	}
	fi, err := os.Lstat(long(src))
	if err != nil {
		return err
	}
	switch {
	case isLinkMode(fi):
		r.LinksSkipped = append(r.LinksSkipped, src) // stays where it is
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
			if err := moveAcross(ctx, join(src, de.Name()), join(dst, de.Name()), r, prog); err != nil {
				if errors.Is(err, ErrCancelled) {
					return err
				}
				r.Errors = append(r.Errors, join(src, de.Name())+": "+err.Error())
			}
		}
		os.Chtimes(long(dst), fi.ModTime(), fi.ModTime())
		if err := os.Remove(long(src)); err != nil { // only succeeds when empty
			r.SourceLeft = append(r.SourceLeft, src)
		}
		return nil
	default:
		if err := copyFile(ctx, src, dst, fi, prog); err != nil {
			return err
		}
		r.Copied++
		if err := os.Remove(long(src)); err != nil {
			// The copy is complete; both exist. Never a loss.
			r.Errors = append(r.Errors, src+": copied, but the original could not be removed: "+err.Error())
		}
		return nil
	}
}
