package ops

import (
	"errors"
	"io/fs"
	"os"
	"time"
)

// DeletePlan is what the confirmation dialog shows before anything is
// deleted. Building it changes nothing. Links are counted as one item and
// never entered (AD-4).
type DeletePlan struct {
	Paths   []string // full paths of the selected items
	Files   int      // files, including those inside selected folders
	Dirs    int      // folders, including the selected ones
	Links   int      // links/junctions (removed themselves, targets untouched)
	Bytes   int64
	Partial bool     // counting stopped early (very large folder); totals are "at least"
	TooLong []string // paths the Recycle Bin cannot take (over 259 characters)
}

// ErrNoRecycleBin: this drive has no Recycle Bin (e.g. some USB sticks,
// network shares). Nothing was deleted.
var ErrNoRecycleBin = errors.New("this drive has no Recycle Bin")

// ErrAborted: the user said no to Windows' own warning that an item would be
// deleted permanently instead of recycled.
var ErrAborted = errors.New("cancelled")

const (
	planMaxEntries = 200000
	planMaxTime    = 3 * time.Second
)

// PlanDelete counts what deleting names in dir would remove.
func PlanDelete(dir string, names []string) DeletePlan {
	var p DeletePlan
	seen := 0
	start := time.Now()
	for _, n := range names {
		full := join(dir, n)
		p.Paths = append(p.Paths, full)
		if len(full) > 259 {
			p.TooLong = append(p.TooLong, full)
		}
		fi, err := os.Lstat(long(full))
		if err != nil {
			continue
		}
		if isLinkMode(fi) {
			p.Links++
			continue
		}
		if !fi.IsDir() {
			p.Files++
			p.Bytes += fi.Size()
			continue
		}
		p.Dirs++
		walk(full, &p, &seen, start)
	}
	return p
}

func walk(dir string, p *DeletePlan, seen *int, start time.Time) {
	des, err := os.ReadDir(long(dir))
	if err != nil {
		return
	}
	for _, de := range des {
		*seen++
		if *seen > planMaxEntries || time.Since(start) > planMaxTime {
			p.Partial = true
			return
		}
		fi, err := de.Info()
		if err != nil {
			continue
		}
		switch {
		case isLinkMode(fi):
			p.Links++
		case fi.IsDir():
			p.Dirs++
			walk(join(dir, de.Name()), p, seen, start)
			if p.Partial {
				return
			}
		default:
			p.Files++
			p.Bytes += fi.Size()
		}
	}
}

// Since Go 1.23 a junction is reported as ModeIrregular, a symbolic link as
// ModeSymlink. Neither is ever entered.
func isLinkMode(fi fs.FileInfo) bool {
	return fi.Mode()&(fs.ModeSymlink|fs.ModeIrregular) != 0
}
