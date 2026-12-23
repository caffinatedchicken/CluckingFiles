package main

import (
	"syscall"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/theme"
)

// ---- skins ----
//
// Colours come from internal/theme. Windows paints the parts it owns: the
// menu bar, the tab row and dialogs keep the system look – said plainly in
// the docs rather than faked with owner-drawing.

var (
	uxtheme             = syscall.NewLazyDLL("uxtheme.dll")
	dwmapi              = syscall.NewLazyDLL("dwmapi.dll")
	comdlg32            = syscall.NewLazyDLL("comdlg32.dll")
	pSetWindowTheme     = uxtheme.NewProc("SetWindowTheme")
	pDwmSetWindowAttr   = dwmapi.NewProc("DwmSetWindowAttribute")
	pChooseColorW       = comdlg32.NewProc("ChooseColorW")
	pCreateSolidBrush   = gdi32.NewProc("CreateSolidBrush")
	pSetTextColor       = gdi32.NewProc("SetTextColor")
	pSetBkColor         = gdi32.NewProc("SetBkColor")
	pGetSysColor        = user32.NewProc("GetSysColor")
	pGetSysColorBrush   = user32.NewProc("GetSysColorBrush")
	pSetClassLongPtrW   = user32.NewProc("SetClassLongPtrW")
	pRedrawWindow       = user32.NewProc("RedrawWindow")
	curTheme            *theme.Theme
	winBrush, surfBrush uintptr
	customColors        [16]uint32
)

const (
	wmCtlColorEdit   = 0x0133
	wmCtlColorBtn    = 0x0135
	wmCtlColorStatic = 0x0138
	lvmSetBkColor    = 0x1001
	lvmSetTextColor  = 0x1024
	lvmSetTextBk     = 0x1026
	lvmGetHeader     = 0x101F
	cmdThemeBase     = 1900 // + index: 0 = system, 1.. = presets
	cmdThemeCustom   = 1950
	cmdLangAuto      = 1960
	cmdLangDa        = 1961
	cmdLangEn        = 1962
	cmdListFont      = 1970
	cmdBoldFolders   = 1971
	cmdItalicHidden  = 1972
	cmdSelColor      = 1973
	cmdSelColorReset = 1974
)

type CHOOSECOLORW struct {
	Size     uint32
	Owner    HWND
	Inst     uintptr
	Result   uint32
	Custom   *[16]uint32
	Flags    uint32
	CustData uintptr
	Hook     uintptr
	Template *uint16
}

func themeKeys() []string {
	keys := []string{theme.System}
	for _, p := range theme.Presets {
		keys = append(keys, p.Key)
	}
	return keys
}

func setTheme(h HWND, name string) {
	var n uintptr
	if name != "" {
		n = uintptr(unsafe.Pointer(u16(name)))
	}
	if pSetWindowTheme.Find() == nil {
		pSetWindowTheme.Call(h, n, 0) // NULL = Windows' default look again
	}
}

func applyTheme() {
	t := theme.Resolve(cfg.Theme, cfg.ThemeBase)
	if t != nil && cfg.SelColor != 0 { // the user's own selection colour, kept readable
		t.Selection, t.SelText = cfg.SelColor&0xFFFFFF, t.Text
		t.Finish()
	}
	curTheme = t
	for _, b := range []*uintptr{&winBrush, &surfBrush} {
		if *b != 0 {
			pDeleteObject.Call(*b)
			*b = 0
		}
	}
	bg, fg := uint32(0), uint32(0)
	cls := uintptr(16) // COLOR_BTNFACE + 1
	if t != nil {
		winBrush, _, _ = pCreateSolidBrush.Call(uintptr(theme.COLORREF(t.Window)))
		surfBrush, _, _ = pCreateSolidBrush.Call(uintptr(theme.COLORREF(t.Surface)))
		bg, fg = theme.COLORREF(t.Surface), theme.COLORREF(t.Text)
		cls = winBrush
	} else {
		b, _, _ := pGetSysColor.Call(5) // COLOR_WINDOW
		f, _, _ := pGetSysColor.Call(8) // COLOR_WINDOWTEXT
		bg, fg = uint32(b), uint32(f)
	}
	dark := ""
	if t != nil && t.Dark {
		dark = "DarkMode_Explorer"
	}
	for _, p := range panes {
		if p == nil {
			continue
		}
		send(p.list, lvmSetBkColor, 0, uintptr(bg))
		send(p.list, lvmSetTextBk, 0, uintptr(bg))
		send(p.list, lvmSetTextColor, 0, uintptr(fg))
		setTheme(p.list, dark)
		if hdr := send(p.list, lvmGetHeader, 0, 0); hdr != 0 {
			if dark != "" {
				setTheme(HWND(hdr), "DarkMode_ItemsView")
			} else {
				setTheme(HWND(hdr), "")
			}
		}
		setTheme(p.filterEd, dark)
	}
	for _, b := range fkeyBtns {
		setTheme(b, dark)
	}
	pSetClassLongPtrW.Call(mainWnd, ^uintptr(9), cls) // GCLP_HBRBACKGROUND = -10
	titleBar(t)
	skinBrushes(t)
	applyIcons()
	refreshMenuBar()
	pRedrawWindow.Call(mainWnd, 0, 0, 0x1|0x4|0x80|0x400) // INVALIDATE|ERASE|ALLCHILDREN|FRAME
}

// titleBar colours the window caption on Windows 11 (documented DWM
// attributes; older Windows ignores them).
func titleBar(t *theme.Theme) {
	if pDwmSetWindowAttr.Find() != nil {
		return
	}
	set := func(attr uintptr, v uint32) {
		pDwmSetWindowAttr.Call(mainWnd, attr, uintptr(unsafe.Pointer(&v)), 4)
	}
	if t == nil {
		set(20, 0)          // DWMWA_USE_IMMERSIVE_DARK_MODE off
		set(35, 0xFFFFFFFF) // DWMWA_CAPTION_COLOR = DWMWA_COLOR_DEFAULT
		set(36, 0xFFFFFFFF) // DWMWA_TEXT_COLOR
		return
	}
	d := uint32(0)
	if t.Dark {
		d = 1
	}
	set(20, d)
	set(35, theme.COLORREF(t.Window))
	set(36, theme.COLORREF(t.Text))
}

// ctlColor answers WM_CTLCOLOR* while a skin is on; ok = false means let
// Windows paint as usual.
func ctlColor(msg uint32, hdc uintptr, ctl HWND) (uintptr, bool) {
	t := curTheme
	if t == nil {
		return 0, false
	}
	switch msg {
	case wmCtlColorEdit:
		pSetTextColor.Call(hdc, uintptr(theme.COLORREF(t.Text)))
		pSetBkColor.Call(hdc, uintptr(theme.COLORREF(t.Surface)))
		return surfBrush, true
	case wmCtlColorStatic, wmCtlColorBtn:
		col := t.Text
		for i, p := range panes {
			if p != nil && ctl == p.footer {
				col = t.Muted
			}
			if p != nil && ctl == p.label {
				col = t.Muted
				if i == active {
					col = t.Accent
				}
			}
		}
		pSetTextColor.Call(hdc, uintptr(theme.COLORREF(col)))
		pSetBkColor.Call(hdc, uintptr(theme.COLORREF(t.Window)))
		return winBrush, true
	}
	return 0, false
}

func themeCommand(id int) bool {
	keys := themeKeys()
	switch {
	case id >= cmdThemeBase && id < cmdThemeBase+len(keys):
		cfg.Theme = keys[id-cmdThemeBase]
	case id == cmdThemeCustom:
		cc := CHOOSECOLORW{Owner: mainWnd, Custom: &customColors, Flags: 0x1 | 0x2} // CC_RGBINIT | CC_FULLOPEN
		cc.Size = uint32(unsafe.Sizeof(cc))
		start := cfg.ThemeBase
		if start == 0 {
			start = 0x2B3A4A
		}
		cc.Result = theme.COLORREF(start)
		r, _, _ := pChooseColorW.Call(uintptr(unsafe.Pointer(&cc)))
		focusActive()
		if r == 0 {
			return true // cancelled: nothing changes
		}
		cfg.Theme, cfg.ThemeBase = theme.Custom, theme.FromCOLORREF(cc.Result)
	case id == cmdListFont:
		pickListFont()
		return true
	case id == cmdBoldFolders:
		cfg.NoBoldFolders = !cfg.NoBoldFolders
	case id == cmdItalicHidden:
		cfg.ItalicHidden = !cfg.ItalicHidden
	case id == cmdSelColor:
		cc := CHOOSECOLORW{Owner: mainWnd, Custom: &customColors, Flags: 0x1 | 0x2}
		cc.Size = uint32(unsafe.Sizeof(cc))
		start := cfg.SelColor
		if start == 0 && curTheme != nil {
			start = curTheme.Selection
		}
		cc.Result = theme.COLORREF(start)
		r, _, _ := pChooseColorW.Call(uintptr(unsafe.Pointer(&cc)))
		focusActive()
		if r == 0 {
			return true
		}
		cfg.SelColor = theme.FromCOLORREF(cc.Result)
		if cfg.SelColor == 0 {
			cfg.SelColor = 0x010101 // pure black: 0 means "the skin's own"
		}
	case id == cmdSelColorReset:
		cfg.SelColor = 0
	case id >= cmdLangAuto && id <= cmdLangEn:
		cfg.Lang = []string{"", "da", "en"}[id-cmdLangAuto]
		saveState()
		updateMenuChecks()
		setText(statusLbl, tr("lang.restart"))
		return true
	default:
		return false
	}
	saveState()
	applyTheme()
	updateMenuChecks()
	updateLabels()
	return true
}

func themeMenu() uintptr {
	sub, _, _ := pCreatePopupMenu.Call()
	for i, k := range themeKeys() {
		pAppendMenuW.Call(sub, mfString, uintptr(cmdThemeBase+i), uintptr(unsafe.Pointer(u16(tr("theme."+k)))))
	}
	pAppendMenuW.Call(sub, mfSeparator, 0, 0)
	pAppendMenuW.Call(sub, mfString, cmdThemeCustom, uintptr(unsafe.Pointer(u16(tr("theme.custom")))))
	pAppendMenuW.Call(sub, mfSeparator, 0, 0)
	for _, it := range []struct {
		id  int
		key string
	}{{cmdListFont, "txt.font"}, {cmdBoldFolders, "txt.boldfolders"}, {cmdItalicHidden, "txt.italichidden"},
		{cmdSelColor, "txt.selcolor"}, {cmdSelColorReset, "txt.selreset"}} {
		pAppendMenuW.Call(sub, mfString, uintptr(it.id), uintptr(unsafe.Pointer(u16(tr(it.key)))))
	}
	return sub
}

func langMenu() uintptr {
	sub, _, _ := pCreatePopupMenu.Call()
	for i, k := range []string{"lang.auto", "lang.da", "lang.en"} {
		pAppendMenuW.Call(sub, mfString, uintptr(cmdLangAuto+i), uintptr(unsafe.Pointer(u16(tr(k)))))
	}
	return sub
}

func themeMenuChecks(check func(int, bool)) {
	cur := cfg.Theme
	if cur == "" {
		cur = theme.System
	}
	for i, k := range themeKeys() {
		check(cmdThemeBase+i, cur == k)
	}
	check(cmdThemeCustom, cur == theme.Custom)
	check(cmdBoldFolders, !cfg.NoBoldFolders)
	check(cmdItalicHidden, cfg.ItalicHidden)
	check(cmdSelColorReset, cfg.SelColor == 0)
	for i, l := range []string{"", "da", "en"} {
		check(cmdLangAuto+i, cfg.Lang == l)
	}
}
