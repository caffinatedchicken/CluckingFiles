package icons

import (
	"testing"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
	"github.com/caffinatedchicken/CluckingFiles/internal/theme"
)

func TestFor(t *testing.T) {
	cases := map[string]listing.Entry{
		"audio":       {Name: "01-pain.FLAC", Kind: listing.File},
		"video":       {Name: "clip.mkv", Kind: listing.File},
		"archive":     {Name: "x.tar.gz", Kind: listing.File},
		"code":        {Name: "main.go", Kind: listing.File},
		"file":        {Name: "README", Kind: listing.File},
		"folder":      {Name: "Album", Kind: listing.Dir},
		"folder-open": {Name: "..", Kind: listing.Up},
		"drive":       {Name: `C:\`, Kind: listing.Drive},
		"server":      {Name: `\\nas\music`, Kind: listing.Drive},
	}
	for want, e := range cases {
		if got := For(e); got != want {
			t.Errorf("%s: got %s want %s", e.Name, got, want)
		}
	}
	if For(listing.Entry{Name: "stream.ts", Kind: listing.File}) != "video" {
		t.Error(".ts should be video")
	}
	if Index("code") != len(Names)-1 || Index("nope") != 0 {
		t.Error("index")
	}
}

func TestSizeFor(t *testing.T) {
	for dpi, want := range map[int]int{96: 16, 120: 16, 144: 24, 168: 24, 192: 32, 288: 48} {
		if got := SizeFor(dpi); got != want {
			t.Errorf("dpi %d: got %d want %d", dpi, got, want)
		}
	}
}

func TestAllGlyphsLoadAndStayVisible(t *testing.T) {
	surfaces := []struct{ bg, fg uint32 }{{0xFFFFFF, 0x000000}}
	for _, p := range theme.Presets {
		surfaces = append(surfaces, struct{ bg, fg uint32 }{p.Surface, p.Text})
	}
	for _, s := range Sizes {
		for _, n := range Names {
			img, err := Load(n, s)
			if err != nil {
				t.Fatalf("%s %d: %v", n, s, err)
			}
			if img.Bounds().Dx() != s || img.Bounds().Dy() != s {
				t.Fatalf("%s %d: wrong size %v", n, s, img.Bounds())
			}
			for _, sf := range surfaces {
				c := Readable(Average(img), sf.bg, sf.fg)
				if theme.Contrast(c, sf.bg) < 3 {
					t.Errorf("%s on %06X: contrast %.2f", n, sf.bg, theme.Contrast(c, sf.bg))
				}
			}
		}
	}
	img, _ := Load("folder", 16)
	tinted := Tint(img, 0x123456)
	for i := 0; i+3 < len(tinted.Pix); i += 4 {
		if tinted.Pix[i+3] != img.Pix[i+3] {
			t.Fatal("tint changed alpha")
		}
	}
}
