package main

import (
	"unsafe"
)

// ---- folders in bold ----
//
// The file lists ask for custom drawing (NM_CUSTOMDRAW, documented): before
// each row is drawn, rows that open as a folder (folders, "..", drives,
// links to folders) get a bold copy of the normal font.

var boldFont uintptr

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

func makeBoldFont() {
	if boldFont != 0 {
		pDeleteObject.Call(boldFont)
	}
	boldFont, _, _ = pCreateFontW.Call(uintptr(int(-scale(12))), 0, 0, 0, 700, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(u16("Segoe UI"))))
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
		if boldFont != 0 && i >= 0 && i < len(p.entries) && p.entries[i].IsContainer() {
			pSelectObject.Call(cd.HDC, boldFont)
			changed = true
		}
		if changed {
			return 0x2 // CDRF_NEWFONT
		}
	}
	return 0 // CDRF_DODEFAULT
}
