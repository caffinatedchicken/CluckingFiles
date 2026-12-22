package main

import (
	"strings"
	"unicode"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/theme"
)

// ---- skinned menu bar ----
//
// With a skin on, the top-level menu bar items are owner-drawn (documented
// MF_OWNERDRAW + WM_MEASUREITEM/WM_DRAWITEM) and the bar background comes
// from SetMenuInfo. The drop-down menus keep Windows' own look. Alt+letter
// keeps working through WM_MENUCHAR.

var (
	pDrawTextW        = user32.NewProc("DrawTextW")
	pFillRect         = user32.NewProc("FillRect")
	pGetDC            = user32.NewProc("GetDC")
	pReleaseDC        = user32.NewProc("ReleaseDC")
	pSetMenuInfo      = user32.NewProc("SetMenuInfo")
	pGetSystemMetrics = user32.NewProc("GetSystemMetrics")
	pSelectObject     = gdi32.NewProc("SelectObject")
	pSetBkMode        = gdi32.NewProc("SetBkMode")
	pGetTextExtentW   = gdi32.NewProc("GetTextExtentPoint32W")
	menuTitles        []string
	menuOwnerDrawn    bool
	menuHotBrush      uintptr
)

const (
	wmMeasureItem = 0x002C
	wmDrawItem    = 0x002B
	wmMenuChar    = 0x0120
	mfOwnerDraw   = 0x0100
	odtMenu       = 1
)

type MEASUREITEMSTRUCT struct {
	CtlType, CtlID, ItemID, ItemWidth, ItemHeight uint32
	ItemData                                      uintptr
}

type DRAWITEMSTRUCT struct {
	CtlType, CtlID, ItemID, ItemAction, ItemState uint32
	HwndItem                                      HWND
	HDC                                           uintptr
	Rc                                            [4]int32
	ItemData                                      uintptr
}

type MENUINFO struct {
	Size, Mask, Style, YMax uint32
	Back                    uintptr
	ContextHelpID           uint32
	MenuData                uintptr
}

// addTopMenu appends one top-level menu, owner-drawn while a skin is on.
func addTopMenu(sub uintptr, title string) {
	idx := len(menuTitles)
	menuTitles = append(menuTitles, title)
	if curTheme != nil {
		pAppendMenuW.Call(menuBar, mfOwnerDraw|0x10, sub, uintptr(idx)) // MF_POPUP, item data = index
		return
	}
	pAppendMenuW.Call(menuBar, mfString|0x10, sub, uintptr(unsafe.Pointer(u16(title))))
}

// refreshMenuBar rebuilds the bar when a skin is switched on or off, and
// recolours its background.
func refreshMenuBar() {
	if menuBar == 0 {
		return
	}
	if (curTheme != nil) != menuOwnerDrawn {
		old := menuBar
		buildMenu(mainWnd) // sets the new bar
		pDestroyMenu.Call(old)
	}
	menuOwnerDrawn = curTheme != nil
	if menuHotBrush != 0 {
		pDeleteObject.Call(menuHotBrush)
		menuHotBrush = 0
	}
	mi := MENUINFO{Mask: 0x2} // MIM_BACKGROUND
	mi.Size = uint32(unsafe.Sizeof(mi))
	if t := curTheme; t != nil {
		mi.Back = winBrush
		menuHotBrush, _, _ = pCreateSolidBrush.Call(uintptr(theme.COLORREF(theme.Mix(t.Window, t.Accent, 0.22))))
	}
	pSetMenuInfo.Call(menuBar, uintptr(unsafe.Pointer(&mi)))
	pDrawMenuBar.Call(mainWnd)
}

func measureMenuItem(m *MEASUREITEMSTRUCT) bool {
	if m.CtlType != odtMenu || int(m.ItemData) >= len(menuTitles) {
		return false
	}
	text := strings.ReplaceAll(menuTitles[m.ItemData], "&", "")
	dc, _, _ := pGetDC.Call(mainWnd)
	old, _, _ := pSelectObject.Call(dc, font)
	var sz [2]int32
	s := u16(text)
	pGetTextExtentW.Call(dc, uintptr(unsafe.Pointer(s)), uintptr(len([]rune(text))), uintptr(unsafe.Pointer(&sz)))
	pSelectObject.Call(dc, old)
	pReleaseDC.Call(mainWnd, dc)
	m.ItemWidth = uint32(sz[0]) + uint32(scale(8))
	h, _, _ := pGetSystemMetrics.Call(15) // SM_CYMENU
	m.ItemHeight = uint32(h)
	return true
}

func drawMenuItem(d *DRAWITEMSTRUCT) bool {
	t := curTheme
	if d.CtlType != odtMenu || t == nil || int(d.ItemData) >= len(menuTitles) {
		return false
	}
	br := winBrush
	if d.ItemState&(0x1|0x40) != 0 && menuHotBrush != 0 { // ODS_SELECTED | ODS_HOTLIGHT
		br = menuHotBrush
	}
	pFillRect.Call(d.HDC, uintptr(unsafe.Pointer(&d.Rc)), br)
	col := t.Text
	if d.ItemState&0x4 != 0 { // ODS_DISABLED (inactive window)
		col = t.Muted
	}
	pSetTextColor.Call(d.HDC, uintptr(theme.COLORREF(col)))
	pSetBkMode.Call(d.HDC, 1) // TRANSPARENT
	old, _, _ := pSelectObject.Call(d.HDC, font)
	flags := uintptr(0x1 | 0x4 | 0x20) // DT_CENTER | DT_VCENTER | DT_SINGLELINE
	if d.ItemState&0x100 != 0 {        // ODS_NOACCEL: hide underline until Alt
		flags |= 0x100000 // DT_HIDEPREFIX
	}
	pDrawTextW.Call(d.HDC, uintptr(unsafe.Pointer(u16(menuTitles[d.ItemData]))), ^uintptr(0), uintptr(unsafe.Pointer(&d.Rc)), flags)
	pSelectObject.Call(d.HDC, old)
	return true
}

// menuChar maps Alt+letter to an owner-drawn top-level item.
func menuChar(wp, lp uintptr) (uintptr, bool) {
	if !menuOwnerDrawn || lp != menuBar {
		return 0, false
	}
	ch := unicode.ToLower(rune(wp & 0xFFFF))
	for i, t := range menuTitles {
		r := []rune(t)
		for j := 0; j+1 < len(r); j++ {
			if r[j] == '&' && unicode.ToLower(r[j+1]) == ch {
				return uintptr(i) | 2<<16, true // MNC_EXECUTE
			}
		}
	}
	return 0, false
}
