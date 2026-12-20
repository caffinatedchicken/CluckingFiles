package ops

import (
	"context"
	"os"
)

// PurgeResult says exactly what a permanent delete removed.
type PurgeResult struct {
	Files, Dirs, Links int
	Errors             []string // items that could not be removed (e.g. read-only, in use); the rest continued
}

// DeletePermanent removes the planned items for good – no Recycle Bin.
// A link (junction or symbolic link) is removed itself and is never entered,
// so what it points to is never touched. Read-only items are not forced:
// they are reported. Cancel stops between items.
func DeletePermanent(ctx context.Context, p DeletePlan, prog *Progress) (PurgeResult, error) {
	var r PurgeResult
	for _, path := range p.Paths {
		if err := purge(ctx, path, &r, prog); err != nil {
			return r, err
		}
	}
	return r, nil
}

func purge(ctx context.Context, path string, r *PurgeResult, prog *Progress) error {
	if ctx.Err() != nil {
		return ErrCancelled
	}
	fi, err := os.Lstat(long(path))
	if err != nil {
		r.Errors = append(r.Errors, path+": "+err.Error())
		return nil
	}
	switch {
	case isLinkMode(fi):
		// os.Remove on a link removes the link only (RemoveDirectoryW / DeleteFileW).
		if err := os.Remove(long(path)); err != nil {
			r.Errors = append(r.Errors, path+": "+err.Error())
		} else {
			r.Links++
		}
	case fi.IsDir():
		des, err := os.ReadDir(long(path))
		if err != nil {
			r.Errors = append(r.Errors, path+": "+err.Error())
			return nil
		}
		for _, de := range des {
			if err := purge(ctx, join(path, de.Name()), r, prog); err != nil {
				return err
			}
		}
		if err := os.Remove(long(path)); err != nil {
			r.Errors = append(r.Errors, path+": "+err.Error())
		} else {
			r.Dirs++
		}
	default:
		if prog != nil {
			prog.Current.Store(fi.Name())
		}
		if err := os.Remove(long(path)); err != nil {
			r.Errors = append(r.Errors, path+": "+err.Error())
		} else {
			r.Files++
			if prog != nil {
				prog.Files.Add(1)
			}
		}
	}
	return nil
}
