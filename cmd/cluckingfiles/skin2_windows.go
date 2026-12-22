package main

import (
	"syscall"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/theme"
)

// ---- skins, part 2: readable column headers, dark tab rows, selection ----
//
// Documented mechanisms only: SetWindowSubclass (comctl32 v6), the header's
// NM_CUSTOMDRAW (text colour), painting the tab row ourselves while a skin is
// on (WM_PAINT/WM_ERASEBKGND – mouse and keyboard stay native), and the list's
// NM_CUSTOMDRAW for selected-row colours. With Windows' colours nothing here
// changes anything.

var (
	pSetWindowSubclass = comctl32.NewProc("SetWindowSubclass")
	pDefSubclassProc   = comctl32.NewProc("DefSubclassProc")
	pBeginPaint        = user32.NewProc("BeginPaint")
	pEndPaint          = user32.NewProc("EndPaint")
	listSubclassCB     = syscall.NewCallback(listSubclass)
	tabSubclassCB      = syscall.NewCallback(tabSubclass)
	tabBrush           uintptr
	accentBrush        uintptr
	mutedBrush         uintptr
)

const (
	wmNotifyMsg   = 0x004E
	wmPaint       = 0x000F
	wmEraseBkgnd  = 0x0014
	tcmGetItemCnt = 0x1304
	tcmGetItemRc  = 0x130A
	tcmGetItemW   = 0x133C
	lvmGetItemSt  = 0x102C
)

type paintStruct struct {
	HDC       uintptr
	Erase     int32
	RcPaint   [4]int32
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type NMLVCUSTOMDRAW struct {
	NMCUSTOMDRAW
	ClrText   uint32
	ClrTextBk uint32
	SubItem   int32
}

func installSubclasses() {
	if pSetWindowSubclass.Find() != nil {
		return
	}
	for _, p := range panes {
		if p != nil {
			pSetWindowSubclass.Call(p.list, listSubclassCB, 1, 0)
			pSetWindowSubclass.Call(p.tabCtl, tabSubclassCB, 2, 0)
		}
	}
}

func defSub(h HWND, msg uint32, wp, lp uintptr) uintptr {
	r, _, _ := pDefSubclassProc.Call(h, uintptr(msg), wp, lp)
	return r
}

// listSubclass colours the column header text (the header reports to the
// list, not to the main window).
func listSubclass(h HWND, msg uint32, wp, lp, id, ref uintptr) uintptr {
	if msg == wmNotifyMsg && curTheme != nil {
		nh := (*NMHDR)(unsafe.Pointer(lp))
		if nh.Code == nmCustomDraw && nh.HwndFrom == HWND(send(h, lvmGetHeader, 0, 0)) {
			cd := (*NMCUSTOMDRAW)(unsafe.Pointer(lp))
			switch cd.DrawStage {
			case 0x1:
				return 0x20 // CDRF_NOTIFYITEMDRAW
			case 0x10001:
				pSetTextColor.Call(cd.HDC, uintptr(theme.COLORREF(curTheme.Text)))
				return 0
			}
		}
	}
	return defSub(h, msg, wp, lp)
}

func tabSubclass(h HWND, msg uint32, wp, lp, id, ref uintptr) uintptr {
	if curTheme != nil {
		switch msg {
		case wmEraseBkgnd:
			return 1
		case wmPaint:
			paintTabs(h)
			return 0
		}
	}
	return defSub(h, msg, wp, lp)
}

func paintTabs(h HWND) {
	t := curTheme
	var ps paintStruct
	dc, _, _ := pBeginPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	defer pEndPaint.Call(h, uintptr(unsafe.Pointer(&ps)))
	var rc [4]int32
	pGetClientRect.Call(h, uintptr(unsafe.Pointer(&rc)))
	pFillRect.Call(dc, uintptr(unsafe.Pointer(&rc)), winBrush)
	isActive := false
	for i, p := range panes {
		if p != nil && p.tabCtl == h {
			isActive = i == active
		}
	}
	sel := int(int32(send(h, tcmGetCurSel, 0, 0)))
	n := int(send(h, tcmGetItemCnt, 0, 0))
	old, _, _ := pSelectObject.Call(dc, font)
	defer pSelectObject.Call(dc, old)
	pSetBkMode.Call(dc, 1) // TRANSPARENT
	buf := make([]uint16, 260)
	for i := 0; i < n; i++ {
		var r [4]int32
		if send(h, tcmGetItemRc, uintptr(i), uintptr(unsafe.Pointer(&r))) == 0 {
			continue
		}
		br, col := tabBrush, t.Muted
		if i == sel {
			br, col = surfBrush, t.Text
		}
		pFillRect.Call(dc, uintptr(unsafe.Pointer(&r)), br)
		if i == sel { // underline: gold for the active pane, muted for the other
			u := r
			u[1] = u[3] - int32(scale(2))
			line := mutedBrush
			if isActive {
				line = accentBrush
			}
			pFillRect.Call(dc, uintptr(unsafe.Pointer(&u)), line)
		}
		it := tcItem{Mask: tcifText, Text: &buf[0], TextMax: int32(len(buf))}
		if send(h, tcmGetItemW, uintptr(i), uintptr(unsafe.Pointer(&it))) == 0 {
			continue
		}
		pSetTextColor.Call(dc, uintptr(theme.COLORREF(col)))
		tr := r
		tr[0] += int32(scale(6))
		tr[2] -= int32(scale(6))
		pDrawTextW.Call(dc, uintptr(unsafe.Pointer(&buf[0])), ^uintptr(0), uintptr(unsafe.Pointer(&tr)),
			0x1|0x4|0x20|0x8000) // CENTER | VCENTER | SINGLELINE | END_ELLIPSIS
	}
}

// selectionColours sets the colours of a selected row while a skin is on.
// It returns true when it changed something (the caller then answers
// CDRF_NEWFONT).
func selectionColours(p *pane, lp uintptr) bool {
	t := curTheme
	if t == nil {
		return false
	}
	cd := (*NMLVCUSTOMDRAW)(unsafe.Pointer(lp))
	i := int(cd.ItemSpec)
	if send(p.list, lvmGetItemSt, uintptr(i), lvisSelected)&lvisSelected == 0 {
		return false
	}
	bg := t.Selection
	if panes[active] != p { // the other pane's selection is shown dimmer
		bg = theme.Mix(t.Surface, t.Selection, 0.55)
	}
	cd.ItemState &^= 0x1 // CDIS_SELECTED: we draw the selection colours instead
	cd.ClrText = theme.COLORREF(t.SelText)
	cd.ClrTextBk = theme.COLORREF(bg)
	return true
}

// skinBrushes (re)creates the extra brushes for the current skin.
func skinBrushes(t *theme.Theme) {
	for _, b := range []*uintptr{&tabBrush, &accentBrush, &mutedBrush} {
		if *b != 0 {
			pDeleteObject.Call(*b)
			*b = 0
		}
	}
	if t == nil {
		return
	}
	tabBrush, _, _ = pCreateSolidBrush.Call(uintptr(theme.COLORREF(theme.Mix(t.Window, t.Surface, 0.5))))
	accentBrush, _, _ = pCreateSolidBrush.Call(uintptr(theme.COLORREF(t.Accent)))
	mutedBrush, _, _ = pCreateSolidBrush.Call(uintptr(theme.COLORREF(t.Muted)))
}
