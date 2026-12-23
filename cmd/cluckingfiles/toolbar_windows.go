package main

import (
	"syscall"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/icons"
	"github.com/caffinatedchicken/CluckingFiles/internal/theme"
)

// ---- toolbar with BAWK Glyphs (optional: Vis → Værktøjslinje) ----
//
// Flat owner-drawn buttons (documented BS_OWNERDRAW + WM_DRAWITEM) so they
// follow the skin, each with a tooltip. Every button only runs a command
// that already exists in the menus; nothing new happens behind them.

type toolButton struct {
	cmd   int
	glyph string
	tip   string // text key (menu text without the key hint is used)
	gapL  bool   // a little space before (group separator)
	hwnd  HWND
	icon  uintptr
	hot   bool // mouse over the button
}

var (
	toolbar = []*toolButton{
		{cmd: cmdRefresh, glyph: "refresh", tip: "m.refresh"},
		{cmd: cmdNewFolder, glyph: "new-folder", tip: "m.newfolder", gapL: true},
		{cmd: cmdCopy, glyph: "copy", tip: "m.copy"},
		{cmd: cmdMove, glyph: "move", tip: "m.move"},
		{cmd: cmdDelete, glyph: "delete", tip: "m.delete"},
		{cmd: cmdSearch, glyph: "search", tip: "m.search", gapL: true},
		{cmd: cmdCompare, glyph: "compare", tip: "m.compare"},
		{cmd: cmdBookmarks, glyph: "bookmark", tip: "m.bookmarks"},
		{cmd: cmdTerminal, glyph: "terminal", tip: "m.terminal", gapL: true},
		{cmd: cmdSSH, glyph: "server", tip: "m.ssh"},
	}
	tooltip          HWND
	toolIconPx       int
	pDrawIconEx      = user32.NewProc("DrawIconEx")
	pTrackMouseEvent = user32.NewProc("TrackMouseEvent")
	toolSubclassCB   = syscall.NewCallback(toolSubclass)
)

const odtButton = 4

type toolInfo struct {
	Size     uint32
	Flags    uint32
	Hwnd     HWND
	ID       uintptr
	Rect     [4]int32
	Inst     uintptr
	Text     *uint16
	LParam   uintptr
	Reserved uintptr
}

func createToolbar(h HWND) {
	tooltip, _, _ = pCreateWindowExW.Call(0x8, uintptr(unsafe.Pointer(u16("tooltips_class32"))), 0,
		0x80000000|0x1|0x2, 0x80000000, 0x80000000, 0x80000000, 0x80000000, h, 0, 0, 0) // WS_EX_TOPMOST; WS_POPUP|TTS_ALWAYSTIP|TTS_NOPREFIX
	for _, b := range toolbar {
		b.hwnd = child(h, "BUTTON", 0xB, 0, b.cmd) // BS_OWNERDRAW, no tab stop: the keyboard stays in the lists
		if pSetWindowSubclass.Find() == nil {
			pSetWindowSubclass.Call(b.hwnd, toolSubclassCB, 3, 0)
		}
		if tooltip != 0 {
			text := tr(b.tip)
			for i, r := range text { // drop the menu's "\tKey" part, keep the key as a hint
				if r == '\t' {
					text = text[:i] + "  (" + text[i+1:] + ")"
					break
				}
			}
			ti := toolInfo{Flags: 0x1 | 0x10, Hwnd: h, ID: b.hwnd, Text: u16(stripAmp(text))} // TTF_IDISHWND | TTF_SUBCLASS
			ti.Size = uint32(unsafe.Sizeof(ti))
			send(tooltip, 0x432, 0, uintptr(unsafe.Pointer(&ti))) // TTM_ADDTOOLW
		}
	}
	showToolbar()
}

func stripAmp(s string) string {
	out := make([]rune, 0, len(s))
	for _, r := range s {
		if r != '&' {
			out = append(out, r)
		}
	}
	return string(out)
}

func toolbarVisible() bool { return !cfg.HideToolbar }

func showToolbar() {
	show := uintptr(0)
	if toolbarVisible() {
		show = 5
	}
	for _, b := range toolbar {
		pShowWindow.Call(b.hwnd, show)
	}
}

// toolbarHeight is the row height (0 when hidden).
func toolbarHeight() int {
	if !toolbarVisible() {
		return 0
	}
	return toolIconSize() + scale(12)
}

func toolIconSize() int { return icons.SizeFor(dpi * 3 / 2) } // a step larger than the list glyphs

func layoutToolbar(x, y int) {
	if !toolbarVisible() {
		return
	}
	bs := toolIconSize() + scale(10)
	for _, b := range toolbar {
		if b.gapL {
			x += scale(10)
		}
		move(b.hwnd, x, y, bs, bs)
		x += bs + scale(2)
	}
}

// toolbarIcons (re)builds the button glyphs for the skin and scaling.
func toolbarIcons() {
	size := toolIconSize()
	var bg, fg uint32
	if t := curTheme; t != nil {
		bg, fg = t.Window, t.Text
	} else {
		b, _, _ := pGetSysColor.Call(15) // COLOR_BTNFACE
		f, _, _ := pGetSysColor.Call(18) // COLOR_BTNTEXT
		bg, fg = theme.FromCOLORREF(uint32(b)), theme.FromCOLORREF(uint32(f))
	}
	for _, b := range toolbar {
		if b.icon != 0 {
			pDestroyIcon.Call(b.icon)
			b.icon = 0
		}
		if img, err := icons.ForSurface(b.glyph, size, bg, fg); err == nil {
			b.icon = glyphIcon(img.Pix, size)
		}
		pInvalidateRect.Call(b.hwnd, 0, 1)
	}
	toolIconPx = size
}

// drawToolButton paints one button: flat background, a lighter one while
// pressed or focused, the glyph centred.
func drawToolButton(d *DRAWITEMSTRUCT) bool {
	if d.CtlType != odtButton {
		return false
	}
	var tb *toolButton
	for _, b := range toolbar {
		if b.hwnd == d.HwndItem {
			tb = b
		}
	}
	if tb == nil {
		return false
	}
	var bg, glow uint32
	pressed := d.ItemState&0x1 != 0 // ODS_SELECTED
	if t := curTheme; t != nil {
		bg, glow = t.Window, t.Accent
	} else {
		c, _, _ := pGetSysColor.Call(15)
		h, _, _ := pGetSysColor.Call(13) // COLOR_HIGHLIGHT
		bg, glow = theme.FromCOLORREF(uint32(c)), theme.FromCOLORREF(uint32(h))
	}
	fill := bg
	switch {
	case pressed:
		fill = theme.Mix(bg, glow, 0.32)
	case tb.hot:
		fill = theme.Mix(bg, glow, 0.14)
	}
	br, _, _ := pCreateSolidBrush.Call(uintptr(theme.COLORREF(fill)))
	pFillRect.Call(d.HDC, uintptr(unsafe.Pointer(&d.Rc)), br)
	pDeleteObject.Call(br)
	if tb.hot || pressed { // thin accent line under the button: the "glow"
		u := d.Rc
		u[1] = u[3] - int32(scale(2))
		lb, _, _ := pCreateSolidBrush.Call(uintptr(theme.COLORREF(theme.Mix(bg, glow, 0.8))))
		pFillRect.Call(d.HDC, uintptr(unsafe.Pointer(&u)), lb)
		pDeleteObject.Call(lb)
	}
	if tb.icon != 0 {
		w, h := int(d.Rc[2]-d.Rc[0]), int(d.Rc[3]-d.Rc[1])
		pDrawIconEx.Call(d.HDC, uintptr(int(d.Rc[0])+(w-toolIconPx)/2), uintptr(int(d.Rc[1])+(h-toolIconPx)/2),
			tb.icon, uintptr(toolIconPx), uintptr(toolIconPx), 0, 0, 3) // DI_NORMAL
	}
	return true
}

type trackMouse struct {
	Size  uint32
	Flags uint32
	Hwnd  HWND
	Hover uint32
}

// toolSubclass notices the mouse entering and leaving a button (WM_MOUSEMOVE
// + TrackMouseEvent → WM_MOUSELEAVE) so it can be drawn "hot".
func toolSubclass(h HWND, msg uint32, wp, lp, id, ref uintptr) uintptr {
	switch msg {
	case 0x0200: // WM_MOUSEMOVE
		for _, b := range toolbar {
			if b.hwnd == h && !b.hot {
				b.hot = true
				tm := trackMouse{Flags: 0x2, Hwnd: h} // TME_LEAVE
				tm.Size = uint32(unsafe.Sizeof(tm))
				pTrackMouseEvent.Call(uintptr(unsafe.Pointer(&tm)))
				pInvalidateRect.Call(h, 0, 0)
			}
		}
	case 0x02A3: // WM_MOUSELEAVE
		for _, b := range toolbar {
			if b.hwnd == h && b.hot {
				b.hot = false
				pInvalidateRect.Call(h, 0, 0)
			}
		}
	}
	return defSub(h, msg, wp, lp)
}
