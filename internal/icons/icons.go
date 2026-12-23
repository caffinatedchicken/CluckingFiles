// Package icons holds the BAWK Glyphs used in the file lists (owner-made
// artwork, "BAWK Glyphs / Forged Edition v0.1", see assets/glyphs-svg) and
// the plain logic around them: which glyph a file gets, which size fits the
// screen scaling, and how a glyph is recoloured to stay visible on a skin.
package icons

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/png"
	"path"
	"strings"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
	"github.com/caffinatedchicken/CluckingFiles/internal/theme"
)

//go:embed glyphs
var files embed.FS

// Names in image-list order.
var Names = []string{"file", "folder", "folder-open", "drive", "server", "audio", "video", "archive", "code"}

// Sizes available, smallest first.
var Sizes = []int{16, 24, 32, 48}

var groups = map[string][]string{
	"audio":   {"m3u", "m3u8", "pls", "flac", "mp3", "wav", "ogg", "opus", "m4a", "m4b", "aac", "wma", "alac", "aiff", "aif", "ape", "dsf", "dff", "mka", "wv"},
	"video":   {"mp4", "mkv", "avi", "mov", "webm", "wmv", "m4v", "flv", "mpg", "mpeg", "ts", "m2ts", "3gp"},
	"archive": {"zip", "7z", "rar", "tar", "gz", "tgz", "bz2", "xz", "zst", "cab", "iso", "lz", "lzma"},
	"code": {"go", "c", "h", "cpp", "hpp", "cc", "cs", "js", "mjs", "ts", "tsx", "jsx", "py", "rs", "java", "kt", "json",
		"xml", "html", "htm", "css", "sh", "ps1", "psm1", "bat", "cmd", "md", "yml", "yaml", "toml", "ini", "sql",
		"lua", "rb", "php", "rc", "manifest", "svg", "cue", "nfo", "log"},
}

var byExt = func() map[string]string {
	m := map[string]string{}
	for g, exts := range groups {
		for _, e := range exts {
			if _, dup := m[e]; !dup {
				m[e] = g
			}
		}
	}
	m["ts"] = "video" // .ts is far more often a video stream than TypeScript in a media library
	return m
}()

// Index returns the glyph's position in Names.
func Index(name string) int {
	for i, n := range Names {
		if n == name {
			return i
		}
	}
	return 0
}

// For picks the glyph for an entry.
func For(e listing.Entry) string {
	switch e.Kind {
	case listing.Up:
		return "folder-open"
	case listing.Dir:
		return "folder"
	case listing.Drive:
		if strings.HasPrefix(e.Name, `\\`) {
			return "server"
		}
		return "drive"
	case listing.Link:
		if e.LinkTo {
			return "folder"
		}
	}
	i := strings.LastIndexByte(e.Name, '.')
	if i < 0 {
		return "file"
	}
	if g, ok := byExt[strings.ToLower(e.Name[i+1:])]; ok {
		return g
	}
	return "file"
}

// SizeFor picks the glyph size for a screen scaling: the largest available
// that is not bigger than the scaled 16 px (+2), so rows do not grow much.
func SizeFor(dpi int) int {
	want := 16*dpi/96 + 2
	best := Sizes[0]
	for _, s := range Sizes {
		if s <= want {
			best = s
		}
	}
	return best
}

// Load decodes one glyph at one size.
func Load(name string, size int) (*image.NRGBA, error) {
	b, err := files.ReadFile(path.Join("glyphs", fmt.Sprint(size), name+".png"))
	if err != nil {
		return nil, err
	}
	img, err := png.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	out := image.NewNRGBA(img.Bounds())
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			out.Set(x, y, img.At(x, y))
		}
	}
	return out, nil
}

// Average is the glyph's own colour (alpha-weighted), 0xRRGGBB.
func Average(img *image.NRGBA) uint32 {
	var r, g, b, a float64
	for i := 0; i+3 < len(img.Pix); i += 4 {
		w := float64(img.Pix[i+3])
		r += float64(img.Pix[i]) * w
		g += float64(img.Pix[i+1]) * w
		b += float64(img.Pix[i+2]) * w
		a += w
	}
	if a == 0 {
		return 0x808080
	}
	return uint32(r/a)<<16 | uint32(g/a)<<8 | uint32(b/a)
}

// Readable keeps the glyph's hue but moves it toward fg until it stands out
// from bg (WCAG 3:1, the bar for icons and other non-text graphics).
func Readable(c, bg, fg uint32) uint32 {
	for f := 0.0; f <= 1.0; f += 0.1 {
		cc := theme.Mix(c, fg, f)
		if theme.Contrast(cc, bg) >= 3 {
			return cc
		}
	}
	return fg
}

// Tint recolours every pixel to c, keeping the glyph's alpha (its shape and
// antialiasing).
func Tint(img *image.NRGBA, c uint32) *image.NRGBA {
	out := image.NewNRGBA(img.Bounds())
	copy(out.Pix, img.Pix)
	for i := 0; i+3 < len(out.Pix); i += 4 {
		out.Pix[i], out.Pix[i+1], out.Pix[i+2] = byte(c>>16), byte(c>>8), byte(c)
	}
	return out
}

// ForSurface loads a glyph ready to draw on bg with text colour fg.
func ForSurface(name string, size int, bg, fg uint32) (*image.NRGBA, error) {
	img, err := Load(name, size)
	if err != nil {
		return nil, err
	}
	return Tint(img, Readable(Average(img), bg, fg)), nil
}
