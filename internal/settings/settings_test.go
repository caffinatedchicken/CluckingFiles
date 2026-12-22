package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveLoadRoundTrip(t *testing.T) {
	d := t.TempDir()
	s, err := Load(d)
	if err != nil || len(s.Bookmarks) != 0 {
		t.Fatal("missing file should be empty, no error", err)
	}
	s.Panes[0] = Pane{Tabs: []Tab{{Path: `C:\a`}, {Path: `C:\Users\æøå`, Sel: "x.txt"}}, Active: 1}
	if !s.AddBookmark(`C:\Cftest`) || s.AddBookmark(`c:\cftest`) {
		t.Fatal("duplicate bookmark handling")
	}
	if err := Save(d, s); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(d, FileName+".tmp")); !os.IsNotExist(err) {
		t.Fatal("temp file left")
	}
	got, err := Load(d)
	if err != nil || got.Panes[0].Active != 1 || got.Panes[0].Tabs[1].Path != `C:\Users\æøå` || got.Bookmarks[0] != `C:\Cftest` {
		t.Fatalf("%+v %v", got, err)
	}
	got.RemoveBookmark(0)
	if len(got.Bookmarks) != 0 {
		t.Fatal("remove")
	}
}

func TestBrokenFileIsReportedNotTrusted(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, FileName), []byte("{not json"), 0o644)
	s, err := Load(d)
	if err == nil || len(s.Bookmarks) != 0 {
		t.Fatal("broken file must give an error and empty settings")
	}
	if b, _ := os.ReadFile(filepath.Join(d, FileName)); string(b) != "{not json" {
		t.Fatal("Load must not touch the broken file")
	}
}

func TestActiveOutOfRange(t *testing.T) {
	d := t.TempDir()
	os.WriteFile(filepath.Join(d, FileName), []byte(`{"panes":[{"tabs":[{"path":"C:\\"}],"active":7},{"tabs":[],"active":0}]}`), 0o644)
	s, err := Load(d)
	if err != nil || s.Panes[0].Active != 0 {
		t.Fatal(s, err)
	}
}

func TestHistory(t *testing.T) {
	var h History
	h.Visit("A") // A → B
	h.Visit("B") // B → C
	if p, ok := h.Back("C"); !ok || p != "B" {
		t.Fatal(p)
	}
	if p, ok := h.Back("B"); !ok || p != "A" {
		t.Fatal(p)
	}
	if _, ok := h.Back("A"); ok {
		t.Fatal("back past start")
	}
	if p, ok := h.Forward("A"); !ok || p != "B" {
		t.Fatal(p)
	}
	h.Visit("B") // new branch clears forward
	if _, ok := h.Forward("D"); ok {
		t.Fatal("forward not cleared")
	}
	for i := 0; i < 80; i++ {
		h.Visit("x")
	}
	if len(h.back) != maxHistory {
		t.Fatal("history not capped")
	}
}

func TestDriveKeyAndDriveLast(t *testing.T) {
	if DriveKey(`c:\Tools\Pain`) != "C:" || DriveKey("relative") != "" {
		t.Fatal(DriveKey(`c:\Tools`))
	}
	d := t.TempDir()
	var s Settings
	s.Panes[0].DriveLast = map[string]string{"C:": `C:\Tools`, "D:": `D:\Music`}
	if err := Save(d, s); err != nil {
		t.Fatal(err)
	}
	r, err := Load(d)
	if err != nil || r.Panes[0].DriveLast["D:"] != `D:\Music` {
		t.Fatalf("%+v %v", r.Panes[0], err)
	}
}
