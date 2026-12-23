package main

import (
	"strings"
	"unsafe"
)

// ---- list fonts and text styles ----
//
// The file lists use their own font (Konfiguration → Skrifttype, default
// Segoe UI 9 pt) with bold / italic variants. Before each row is drawn
// (NM_CUSTOMDRAW, documented) the row gets the variant its style asks for:
// folders bold (on by default), hidden files italic (off by default).

var listFont, boldFont, italicFont, boldItalicFont uintptr

const nmCustomDraw = ^uint32(11) // NM_CUSTOMDRAW = -12

type NMCUSTOMDRAW struct {
	Hdr        NMHDR
	DrawStage  uint32
	HDC        uintptr
	Rc         [4]int32
	ItemSpec   uintptr
	ItemState  uint32
	ItemLParam uintptr
}

type LOGFONTW struct {
	Height, Width, Escapement, Orientation, Weight int32
	Italic, Underline, StrikeOut, CharSet          byte
	OutPrecision, ClipPrecision, Quality, Pitch    byte
	FaceName                                       [32]uint16
}

func listFontFace() string {
	if f := strings.TrimSpace(cfg.ListFont); f != "" {
		return f
	}
	return "Segoe UI"
}

func listFontPt() int {
	if cfg.ListFontPt >= 6 && cfg.ListFontPt <= 36 {
		return cfg.ListFontPt
	}
	return 9
}

// makeBoldFont (re)creates the list font and its variants and gives the
// normal one to the lists.
func makeBoldFont() {
	for _, f := range []*uintptr{&listFont, &boldFont, &italicFont, &boldItalicFont} {
		if *f != 0 {
			pDeleteObject.Call(*f)
			*f = 0
		}
	}
	h := -(listFontPt()*dpi + 36) / 72 // points → pixels, rounded
	face := uintptr(unsafe.Pointer(u16(listFontFace())))
	mk := func(weight, italic uintptr) uintptr {
		f, _, _ := pCreateFontW.Call(uintptr(int(h)), 0, 0, 0, weight, italic, 0, 0, 1, 0, 0, 5, 0, face)
		return f
	}
	listFont, boldFont, italicFont, boldItalicFont = mk(400, 0), mk(700, 0), mk(400, 1), mk(700, 1)
	for _, p := range panes {
		if p != nil && p.list != 0 {
			send(p.list, wmSetFont, listFont, 1)
			fitColumns(p)
		}
	}
}

// customDraw answers NM_CUSTOMDRAW for a file list.
func customDraw(p *pane, lp uintptr) uintptr {
	cd := (*NMCUSTOMDRAW)(unsafe.Pointer(lp))
	switch cd.DrawStage {
	case 0x1: // CDDS_PREPAINT
		return 0x20 // CDRF_NOTIFYITEMDRAW
	case 0x10001: // CDDS_ITEMPREPAINT
		i := int(cd.ItemSpec)
		changed := selectionColours(p, lp)
		if i >= 0 && i < len(p.entries) {
			e := p.entries[i]
			bold := e.IsContainer() && !cfg.NoBoldFolders
			italic := cfg.ItalicHidden && strings.ContainsRune(e.Attr, 'H')
			var f uintptr
			switch {
			case bold && italic:
				f = boldItalicFont
			case bold:
				f = boldFont
			case italic:
				f = italicFont
			}
			if f != 0 {
				pSelectObject.Call(cd.HDC, f)
				changed = true
			}
		}
		if changed {
			return 0x2 // CDRF_NEWFONT
		}
	}
	return 0 // CDRF_DODEFAULT
}

type CHOOSEFONTW struct {
	Size      uint32
	Owner     HWND
	HDC       uintptr
	LogFont   *LOGFONTW
	PointSize int32
	Flags     uint32
	Colors    uint32
	CustData  uintptr
	Hook      uintptr
	Template  *uint16
	Inst      uintptr
	Style     *uint16
	FontType  uint16
	_         uint16
	SizeMin   int32
	SizeMax   int32
}

// pickListFont shows Windows' font dialog for the file lists.
func pickListFont() {
	lf := LOGFONTW{Height: int32(-(listFontPt()*dpi + 36) / 72), Weight: 400, CharSet: 1}
	copy(lf.FaceName[:31], utf16(listFontFace()))
	cf := CHOOSEFONTW{Owner: mainWnd, LogFont: &lf, SizeMin: 6, SizeMax: 36,
		Flags: 0x1 | 0x40 | 0x2000 | 0x10000 | 0x01000000} // SCREENFONTS | INITTOLOGFONTSTRUCT | LIMITSIZE | FORCEFONTEXIST | NOVERTFONTS
	cf.Size = uint32(unsafe.Sizeof(cf))
	pChooseFont := comdlg32.NewProc("ChooseFontW")
	if r, _, _ := pChooseFont.Call(uintptr(unsafe.Pointer(&cf))); r == 0 {
		return // cancelled
	}
	n := 0
	for n < len(lf.FaceName) && lf.FaceName[n] != 0 {
		n++
	}
	cfg.ListFont = string(utf16ToRunes(lf.FaceName[:n]))
	cfg.ListFontPt = int(cf.PointSize+5) / 10 // tenths of a point
	makeBoldFont()
	saveState()
}

func utf16(s string) []uint16 {
	var out []uint16
	for _, r := range s {
		if r < 0x10000 {
			out = append(out, uint16(r))
		}
	}
	return out
}

func utf16ToRunes(u []uint16) []rune {
	out := make([]rune, 0, len(u))
	for _, c := range u {
		out = append(out, rune(c))
	}
	return out
}
