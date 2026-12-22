package theme

import "testing"

func check(t *testing.T, th Theme, name string) {
	t.Helper()
	for _, bg := range []uint32{th.Surface, th.Window} {
		if c := Contrast(th.Text, bg); c < 4.5 {
			t.Errorf("%s: text %06X on %06X contrast %.2f", name, th.Text, bg, c)
		}
		if c := Contrast(th.Accent, bg); c < 3 {
			t.Errorf("%s: accent %06X on %06X contrast %.2f", name, th.Accent, bg, c)
		}
		if c := Contrast(th.Muted, bg); c < 3 {
			t.Errorf("%s: muted %06X on %06X contrast %.2f", name, th.Muted, bg, c)
		}
	}
}

func TestPresetsReadable(t *testing.T) {
	for _, p := range Presets {
		check(t, p, p.Key)
		if (Luminance(p.Surface) < 0.18) != p.Dark {
			t.Errorf("%s: Dark flag does not match its surface", p.Key)
		}
	}
}

func TestFromBaseAlwaysReadable(t *testing.T) {
	// a coarse sweep over the whole colour cube
	for r := uint32(0); r < 256; r += 17 {
		for g := uint32(0); g < 256; g += 17 {
			for b := uint32(0); b < 256; b += 17 {
				c := r<<16 | g<<8 | b
				check(t, FromBase(c), "base")
			}
		}
	}
}

func TestResolveAndColorref(t *testing.T) {
	if Resolve(System, 0) != nil || Resolve("nope", 0) != nil {
		t.Fatal("system/unknown must mean no override")
	}
	if r := Resolve("dark", 0); r == nil || !r.Dark {
		t.Fatal("dark preset")
	}
	if r := Resolve(Custom, 0x336699); r == nil || r.Window != 0x336699 {
		t.Fatal("custom")
	}
	if COLORREF(0x112233) != 0x332211 || FromCOLORREF(0x332211) != 0x112233 {
		t.Fatal("colorref")
	}
	if Mix(0x000000, 0xFFFFFF, 0.5) != 0x808080 {
		t.Fatal(Mix(0, 0xFFFFFF, 0.5))
	}
}

func TestSelectionReadable(t *testing.T) {
	for _, p := range Presets {
		r := Resolve(p.Key, 0)
		if c := Contrast(r.SelText, r.Selection); c < 4.5 {
			t.Errorf("%s: selected text contrast %.2f", p.Key, c)
		}
	}
	for c := uint32(0); c < 0x1000000; c += 0x0F0F0F {
		r := Resolve(Custom, c)
		if Contrast(r.SelText, r.Selection) < 4.5 {
			t.Errorf("custom %06X: selection unreadable", c)
		}
	}
	if Resolve("obsidian", 0).Selection != 0x423827 {
		t.Fatal("obsidian keeps its own selection colour")
	}
}
