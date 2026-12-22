package listing

import (
	"strings"
	"time"
)

// CompareState says how one name differs between two folders.
type CompareState int

const (
	Same        CompareState = iota // same size and modification time (±2 s)
	OnlyLeft                        // exists only on the left
	OnlyRight                       // exists only on the right
	LeftNewer                       // both exist, left is newer
	RightNewer                      // both exist, right is newer
	Differs                         // same time, different size – neither is clearly newer
	KindDiffers                     // a file on one side, a folder or link on the other
)

// TimeTolerance absorbs FAT/exFAT's 2-second timestamps and copies that
// round the time.
const TimeTolerance = 2 * time.Second

// CompareResult is the comparison of two folder listings, by name
// (case-insensitive, as on Windows). Folders are compared by presence only –
// their contents are not opened. Links are never followed.
type CompareResult struct {
	State      map[string]CompareState // key: lower-case name
	SelectL    []int                   // indexes into the left list worth acting on
	SelectR    []int
	Counts     [7]int // per CompareState
	FolderPair int    // folders present on both sides (not compared inside)
}

func comparable(e Entry) bool { return e.Kind == File || e.Kind == Dir || e.Kind == Link }

// Compare compares two listings. Selected on each side: what exists only
// there, what is newer there, and what differs without a clear winner.
func Compare(left, right []Entry) *CompareResult {
	r := &CompareResult{State: map[string]CompareState{}}
	rIdx := map[string]int{}
	for i, e := range right {
		if comparable(e) {
			rIdx[strings.ToLower(e.Name)] = i
		}
	}
	seen := map[string]bool{}
	for i, l := range left {
		if !comparable(l) {
			continue
		}
		k := strings.ToLower(l.Name)
		seen[k] = true
		j, ok := rIdx[k]
		if !ok {
			r.set(k, OnlyLeft)
			r.SelectL = append(r.SelectL, i)
			continue
		}
		rt := right[j]
		var st CompareState
		switch {
		case l.Kind != rt.Kind:
			st = KindDiffers
		case l.Kind != File:
			r.FolderPair++
			continue
		default:
			st = fileState(l, rt)
		}
		r.set(k, st)
		switch st {
		case LeftNewer:
			r.SelectL = append(r.SelectL, i)
		case RightNewer:
			r.SelectR = append(r.SelectR, j)
		case Differs, KindDiffers:
			r.SelectL = append(r.SelectL, i)
			r.SelectR = append(r.SelectR, j)
		}
	}
	for j, e := range right {
		if !comparable(e) {
			continue
		}
		k := strings.ToLower(e.Name)
		if !seen[k] {
			r.set(k, OnlyRight)
			r.SelectR = append(r.SelectR, j)
		}
	}
	return r
}

func (r *CompareResult) set(k string, s CompareState) {
	r.State[k] = s
	r.Counts[s]++
}

func fileState(l, rt Entry) CompareState {
	d := l.Mod.Sub(rt.Mod)
	if d < 0 {
		d = -d
	}
	if d <= TimeTolerance {
		if l.Size == rt.Size {
			return Same
		}
		return Differs
	}
	if l.Mod.After(rt.Mod) {
		return LeftNewer
	}
	return RightNewer
}
