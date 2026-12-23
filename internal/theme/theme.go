// Package theme holds CluckingFiles' colour schemes ("skins"). Colours are
// 0xRRGGBB. Everything here is plain arithmetic so it can be tested; the
// Windows side only paints with the result.
package theme

import "math"

// Theme is one colour scheme.
type Theme struct {
	Key     string
	Window  uint32 // behind the controls: path labels, status line, F-key bar
	Surface uint32 // the file lists and the filter box
	Text    uint32
	Muted   uint32 // inactive pane label
	Accent  uint32 // active pane label
	Dark    bool
	// Selected rows (0 = derived from Surface and Accent by Finish).
	Selection uint32
	SelText   uint32
}

// System means "use Windows' own colours" – no override at all.
const System = "system"

// Custom is a theme derived from one colour the user picked.
const Custom = "custom"

// Presets, in menu order. All original colours – nothing copied.
var Presets = []Theme{
	// Obsidian (owner design 2026-12-23): graphite with antique gold.
	// Obsidian, palette from the owner's "Obsidian Cockpit" brief.
	{Key: "obsidian", Window: 0x101217, Surface: 0x141920, Text: 0xC7D0DC, Muted: 0x9DAAB9, Accent: 0xD9B36B, Dark: true,
		Selection: 0x423827, SelText: 0xEFC981},
	// The owner's bundled skins (palette seeds from the Obsidian brief).
	{Key: "ghost", Window: 0x0B151B, Surface: 0x0F1C23, Text: 0xC0D8DF, Muted: 0x7F9AA3, Accent: 0x60D6E5, Dark: true},
	{Key: "radioegg", Window: 0x0C120C, Surface: 0x101710, Text: 0xB9D1B3, Muted: 0x7E977A, Accent: 0x8DE95A, Dark: true},
	{Key: "crimson", Window: 0x1A1216, Surface: 0x20171C, Text: 0xDFC8C8, Muted: 0xA58E8F, Accent: 0xD68C76, Dark: true},
	// Commander 1998: navy panels and yellow accent. The brief's grey chrome
	// needs a separate text colour per surface – until then the chrome is a
	// deeper navy.
	{Key: "cmd1998", Window: 0x0D1348, Surface: 0x151D64, Text: 0xE3E5FF, Muted: 0xA9AEDB, Accent: 0xFFDF69, Dark: true},
	{Key: "porcelain", Window: 0xD0D2CF, Surface: 0xE9E9E5, Text: 0x343B40, Muted: 0x5E666B, Accent: 0x496E83},
	{Key: "light", Window: 0xF3F1EC, Surface: 0xFFFFFF, Text: 0x1E1E1E, Muted: 0x6B6760, Accent: 0x8A5A00},
	{Key: "dark", Window: 0x202124, Surface: 0x2A2B2F, Text: 0xE8E6E3, Muted: 0x9A9893, Accent: 0xF2B84B, Dark: true},
	{Key: "nightowl", Window: 0x0F1626, Surface: 0x152036, Text: 0xD9E2F2, Muted: 0x8492AA, Accent: 0x7FB2FF, Dark: true},
	{Key: "henhouse", Window: 0xEFE3CF, Surface: 0xFBF4E8, Text: 0x3B2A1A, Muted: 0x7A6650, Accent: 0xB5462B},
	{Key: "coal", Window: 0x000000, Surface: 0x0A0A0A, Text: 0xFFFFFF, Muted: 0xBDBDBD, Accent: 0xFFD400, Dark: true},
}

// Resolve returns the theme for a settings key, or nil for System or an
// unknown key (then Windows' own colours are used).
func Resolve(key string, base uint32) *Theme {
	if key == Custom {
		t := FromBase(base)
		t.Finish()
		return &t
	}
	for i := range Presets {
		if Presets[i].Key == key {
			t := Presets[i]
			t.Finish()
			return &t
		}
	}
	return nil
}

// Finish fills derived colours (selected rows) and keeps them readable.
func (t *Theme) Finish() {
	if t.Selection == 0 && t.SelText == 0 {
		t.Selection = Mix(t.Surface, t.Accent, 0.28)
		t.SelText = t.Text
	}
	if Contrast(t.SelText, t.Selection) < 4.5 {
		t.SelText = 0xFFFFFF
		if Contrast(0x000000, t.Selection) > Contrast(0xFFFFFF, t.Selection) {
			t.SelText = 0x000000
		}
	}
}

// FromBase builds a whole scheme in shades of one colour: the window gets
// the colour itself, the lists a slightly lighter shade, and text and accent
// are chosen so they stay readable (WCAG contrast 4.5 for text, 3 for the
// accent).
func FromBase(c uint32) Theme {
	c &= 0xFFFFFF
	t := Theme{Key: Custom, Window: c, Dark: Luminance(c) < 0.18}
	if t.Dark {
		t.Surface = Mix(c, 0xFFFFFF, 0.07)
		t.Text = Mix(0xFFFFFF, c, 0.08)
		t.Muted = Mix(0xFFFFFF, c, 0.42)
		t.Accent = Mix(saturate(c), 0xFFFFFF, 0.55)
	} else {
		t.Surface = Mix(c, 0xFFFFFF, 0.6)
		t.Text = Mix(0x000000, c, 0.12)
		t.Muted = Mix(0x000000, c, 0.45)
		t.Accent = Mix(saturate(c), 0x000000, 0.55)
	}
	fix := func(fg *uint32, min float64) {
		for _, bg := range []uint32{t.Surface, t.Window} {
			if Contrast(*fg, bg) < min {
				*fg = t.Text
				if Contrast(*fg, bg) < min {
					if t.Dark {
						*fg = 0xFFFFFF
					} else {
						*fg = 0x000000
					}
				}
			}
		}
	}
	// Mid-tone colours can sit where neither black nor white text reaches
	// 4.5:1. Then the shades move a little toward black (dark) or white
	// (light) until the text is readable – readability wins over the exact hue.
	pure := uint32(0x000000)
	far := uint32(0xFFFFFF)
	if t.Dark {
		pure, far = 0xFFFFFF, 0x000000
	}
	for i := 0; i < 20 && (Contrast(t.Text, t.Surface) < 4.5 || Contrast(t.Text, t.Window) < 4.5); i++ {
		t.Text = pure
		if Contrast(pure, t.Surface) < 4.5 || Contrast(pure, t.Window) < 4.5 {
			t.Window = Mix(t.Window, far, 0.06)
			t.Surface = Mix(t.Surface, far, 0.06)
		}
	}
	fix(&t.Muted, 3)
	fix(&t.Accent, 3)
	return t
}

// Mix blends a toward b by f (0 = a, 1 = b).
func Mix(a, b uint32, f float64) uint32 {
	ch := func(s uint) uint32 {
		x, y := float64(a>>s&0xFF), float64(b>>s&0xFF)
		return uint32(math.Round(x+(y-x)*f)) & 0xFF
	}
	return ch(16)<<16 | ch(8)<<8 | ch(0)
}

// saturate pushes a colour away from grey so the accent is a real colour.
func saturate(c uint32) uint32 {
	r, g, b := float64(c>>16&0xFF), float64(c>>8&0xFF), float64(c&0xFF)
	avg := (r + g + b) / 3
	cl := func(v float64) uint32 { return uint32(math.Max(0, math.Min(255, math.Round(v)))) }
	k := 1.8
	return cl(avg+(r-avg)*k)<<16 | cl(avg+(g-avg)*k)<<8 | cl(avg+(b-avg)*k)
}

// Luminance is the WCAG relative luminance (0–1).
func Luminance(c uint32) float64 {
	f := func(v uint32) float64 {
		x := float64(v) / 255
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*f(c>>16&0xFF) + 0.7152*f(c>>8&0xFF) + 0.0722*f(c&0xFF)
}

// Contrast is the WCAG contrast ratio (1–21).
func Contrast(a, b uint32) float64 {
	x, y := Luminance(a), Luminance(b)
	if x < y {
		x, y = y, x
	}
	return (x + 0.05) / (y + 0.05)
}

// COLORREF converts 0xRRGGBB to Windows' 0x00BBGGRR.
func COLORREF(c uint32) uint32 { return c>>16&0xFF | c&0xFF00 | (c&0xFF)<<16 }

// FromCOLORREF converts back.
func FromCOLORREF(c uint32) uint32 { return COLORREF(c) }
