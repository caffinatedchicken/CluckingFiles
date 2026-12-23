// Package settings keeps CluckingFiles' small state between runs: open tabs
// and bookmarks. No telemetry, nothing secret – just folder paths.
package settings

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/caffinatedchicken/CluckingFiles/internal/servers"
)

// Tab is one open tab: its folder and the item that was selected.
type Tab struct {
	Path string `json:"path"`
	Sel  string `json:"sel,omitempty"`
}

// Pane is the tabs of one pane and which one is shown.
type Pane struct {
	Tabs   []Tab `json:"tabs"`
	Active int   `json:"active"`
	// DriveLast remembers the last folder per drive ("C:" -> "C:\\Tools"), so
	// switching back to a drive returns to where you were.
	DriveLast map[string]string `json:"driveLast,omitempty"`
}

// Settings is the whole file.
type Settings struct {
	Version   int      `json:"version"`
	Panes     [2]Pane  `json:"panes"`
	Bookmarks []string `json:"bookmarks"`
	// view
	HideHidden bool `json:"hide_hidden,omitempty"`
	SortKey    int  `json:"sort_key,omitempty"`
	SortDesc   bool `json:"sort_desc,omitempty"`
	// appearance: "" / "system" = Windows' colours, a preset key, or "custom"
	Theme     string `json:"theme,omitempty"`
	ThemeBase uint32 `json:"theme_base,omitempty"` // 0xRRGGBB for "custom"
	Lang      string `json:"lang,omitempty"`       // "" = follow Windows, "da", "en"
	// integration
	HideCluckify bool `json:"hide_cluckify,omitempty"`
	HideToolbar  bool `json:"hide_toolbar,omitempty"`
	// list text
	ListFont      string `json:"list_font,omitempty"`    // "" = Segoe UI
	ListFontPt    int    `json:"list_font_pt,omitempty"` // 0 = 9 pt
	NoBoldFolders bool   `json:"no_bold_folders,omitempty"`
	ItalicHidden  bool   `json:"italic_hidden,omitempty"`
	SelColor      uint32 `json:"sel_color,omitempty"` // 0xRRGGBB; 0 = the skin's own
	// SSH bookmarks (no passwords, ever)
	Servers []servers.Server `json:"servers,omitempty"`
}

const FileName = "CluckingFiles.settings.json"

// Dir picks where the settings live: next to the exe when that folder is
// writable (portable use), otherwise in the user's config folder.
func Dir() string {
	if exe, err := os.Executable(); err == nil {
		d := filepath.Dir(exe)
		if writable(d) {
			return d
		}
	}
	if c, err := os.UserConfigDir(); err == nil {
		return filepath.Join(c, "CluckingFiles")
	}
	return "."
}

func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".cf-write-test-*")
	if err != nil {
		return false
	}
	name := f.Name()
	f.Close()
	os.Remove(name)
	return true
}

// Load reads the settings. A missing file gives empty settings and no error;
// a broken file gives empty settings and the error (the caller says so and
// does not overwrite the broken file until something changes).
func Load(dir string) (Settings, error) {
	var s Settings
	b, err := os.ReadFile(filepath.Join(dir, FileName))
	if errors.Is(err, os.ErrNotExist) {
		return Settings{Version: 1}, nil
	}
	if err != nil {
		return Settings{Version: 1}, err
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return Settings{Version: 1}, err
	}
	for i := range s.Panes {
		if s.Panes[i].Active < 0 || s.Panes[i].Active >= len(s.Panes[i].Tabs) {
			s.Panes[i].Active = 0
		}
	}
	return s, nil
}

// Save writes the settings safely: a temporary file first, then it replaces
// the old one, so a crash never leaves half a file.
func Save(dir string, s Settings) error {
	s.Version = 1
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, FileName+".tmp")
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, FileName))
}

// AddBookmark adds path if it is not there yet (case-insensitive, as on
// Windows) and reports whether it was added.
func (s *Settings) AddBookmark(path string) bool {
	for _, b := range s.Bookmarks {
		if equalFold(b, path) {
			return false
		}
	}
	s.Bookmarks = append(s.Bookmarks, path)
	return true
}

// RemoveBookmark removes the bookmark at index i.
func (s *Settings) RemoveBookmark(i int) {
	if i >= 0 && i < len(s.Bookmarks) {
		s.Bookmarks = append(s.Bookmarks[:i], s.Bookmarks[i+1:]...)
	}
}

func equalFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		x, y := a[i], b[i]
		if 'A' <= x && x <= 'Z' {
			x += 'a' - 'A'
		}
		if 'A' <= y && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

// History is the back/forward list of one tab.
type History struct {
	back, fwd []string
}

const maxHistory = 50

// Visit records leaving from for a new folder: from goes on the back list,
// the forward list is cleared (like a browser).
func (h *History) Visit(from string) {
	h.back = append(h.back, from)
	if len(h.back) > maxHistory {
		h.back = h.back[len(h.back)-maxHistory:]
	}
	h.fwd = nil
}

// Back returns the folder to go back to from cur, or false.
func (h *History) Back(cur string) (string, bool) {
	if len(h.back) == 0 {
		return "", false
	}
	p := h.back[len(h.back)-1]
	h.back = h.back[:len(h.back)-1]
	h.fwd = append(h.fwd, cur)
	return p, true
}

// Forward returns the folder to go forward to from cur, or false.
func (h *History) Forward(cur string) (string, bool) {
	if len(h.fwd) == 0 {
		return "", false
	}
	p := h.fwd[len(h.fwd)-1]
	h.fwd = h.fwd[:len(h.fwd)-1]
	h.back = append(h.back, cur)
	return p, true
}

// DriveKey is the map key for a path's drive: "C:" (upper case), or the
// \\server\share part of a network path; "" when there is none.
func DriveKey(path string) string {
	if len(path) >= 2 && path[1] == ':' && (path[0]|0x20) >= 'a' && (path[0]|0x20) <= 'z' {
		return strings.ToUpper(path[:2])
	}
	return strings.ToUpper(filepath.VolumeName(path)) // network paths (Windows)
}
