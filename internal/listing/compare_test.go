package listing

import (
	"testing"
	"time"
)

func TestCompare(t *testing.T) {
	t0 := time.Date(2026, 12, 22, 20, 0, 0, 0, time.UTC)
	f := func(n string, size int64, mod time.Time) Entry {
		return Entry{Name: n, Kind: File, Size: size, Mod: mod}
	}
	left := []Entry{
		{Name: "..", Kind: Up},
		f("same.flac", 10, t0),
		f("FAT-rounded.flac", 10, t0.Add(time.Second)), // within 2 s
		f("only-left.flac", 1, t0),
		f("newer-left.flac", 5, t0.Add(time.Hour)),
		f("older-left.flac", 5, t0),
		f("differs.flac", 5, t0),
		{Name: "Album", Kind: Dir},
		{Name: "Only dir L", Kind: Dir},
		f("thing", 1, t0),
	}
	right := []Entry{
		{Name: "..", Kind: Up},
		f("SAME.flac", 10, t0), // case-insensitive
		f("fat-rounded.flac", 10, t0),
		f("only-right.flac", 1, t0),
		f("newer-left.flac", 5, t0),
		f("older-left.flac", 5, t0.Add(time.Hour)),
		f("differs.flac", 6, t0),
		{Name: "album", Kind: Dir},
		{Name: "thing", Kind: Dir}, // file vs folder
	}
	r := Compare(left, right)
	want := map[string]CompareState{
		"same.flac": Same, "fat-rounded.flac": Same, "only-left.flac": OnlyLeft, "only-right.flac": OnlyRight,
		"newer-left.flac": LeftNewer, "older-left.flac": RightNewer, "differs.flac": Differs,
		"only dir l": OnlyLeft, "thing": KindDiffers,
	}
	for k, s := range want {
		if r.State[k] != s {
			t.Errorf("%s: got %d want %d", k, r.State[k], s)
		}
	}
	if _, ok := r.State[".."]; ok {
		t.Error(".. must not be compared")
	}
	if r.FolderPair != 1 {
		t.Errorf("folder pairs %d", r.FolderPair)
	}
	// left selects: only-left(3), newer-left(4), differs(6), only dir(8), thing(9)
	if got := r.SelectL; len(got) != 5 || got[0] != 3 || got[4] != 9 {
		t.Errorf("SelectL %v", got)
	}
	// right selects: older-left(5), differs(6), thing(8), only-right(3)
	if got := r.SelectR; len(got) != 4 {
		t.Errorf("SelectR %v", got)
	}
	if r.Counts[Same] != 2 {
		t.Errorf("same count %d", r.Counts[Same])
	}
}

func TestCompareEmpty(t *testing.T) {
	r := Compare(nil, []Entry{{Name: "a", Kind: File}})
	if r.Counts[OnlyRight] != 1 || len(r.SelectL) != 0 {
		t.Fatal(r)
	}
}
