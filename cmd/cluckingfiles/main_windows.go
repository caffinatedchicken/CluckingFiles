// CluckingFiles – dual-pane file manager for Windows.
//
// Milestone 1b-1: browsing, new folder and rename. Every change goes through
// internal/ops; copy, move and delete follow in the next M1b steps.
package main

import (
	"context"
	"errors"
	"fmt"
	"github.com/caffinatedchicken/CluckingFiles/internal/icons"
	"github.com/caffinatedchicken/CluckingFiles/internal/settings"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
	"github.com/caffinatedchicken/CluckingFiles/internal/ops"
	"github.com/caffinatedchicken/CluckingFiles/internal/version"
)

type pane struct {
	list, label HWND
	tabCtl      HWND
	tabs        []*tabState
	cur         int
	ready       bool            // history starts after the first folder is shown
	all         []listing.Entry // the whole folder; entries is the filtered view
	filter      string
	filterEd    HWND
	search      *searchState // non-nil while the pane shows search results
	path        string       // "" = drive list
	entries     []listing.Entry
	driveLast   map[string]string // last folder per drive (see settings.DriveKey)
	footer      HWND              // per-pane line: counts, selection, free space
	pathEd      HWND              // Ctrl+L: type or paste a path
}

var (
	mainWnd            HWND
	panes              [2]*pane
	active             int
	statusLbl, hintLbl HWND
	font               uintptr
	dpi                = 96
)

func scale(x int) int { return x * dpi / 96 }

func main() {
	runtime.LockOSThread()
	if l, _, _ := kernel32.NewProc("GetUserDefaultUILanguage").Call(); l&0x3FF == 0x06 {
		lang = "da"
	}
	if s, err := settings.Load(settings.Dir()); err == nil && (s.Lang == "da" || s.Lang == "en") {
		lang = s.Lang // the user's own choice wins over Windows' language
	}
	icc := INITCOMMONCONTROLSEX{Size: uint32(unsafe.Sizeof(INITCOMMONCONTROLSEX{})), ICC: 0x1 | 0x8} // ICC_LISTVIEW_CLASSES | ICC_TAB_CLASSES
	pInitCommonControls.Call(uintptr(unsafe.Pointer(&icc)))

	inst, _, _ := pGetModuleHandleW.Call(0)
	cursor, _, _ := pLoadCursorW.Call(0, 32512) // IDC_ARROW
	icon, _, _ := pLoadIconW.Call(inst, 1)
	cls := u16("CluckingFilesMain")
	wc := WNDCLASSEXW{
		WndProc:    syscall.NewCallback(wndProc),
		Instance:   inst,
		Icon:       icon,
		IconSm:     icon,
		Cursor:     cursor,
		Background: 16, // COLOR_BTNFACE + 1
		ClassName:  cls,
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))

	title := fmt.Sprintf(tr("title"), version.Version)
	pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(title))),
		wsOverlappedWindow|wsVisible|wsClipChildren,
		cwUseDefault, cwUseDefault, uintptr(scale(1100)), uintptr(scale(700)), 0, 0, inst, 0)

	var m MSG
	for {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if (m.Message == wmKeyDown || m.Message == wmSysKeyDown) && handleKey(m.Hwnd, m.WParam) {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}
}

// handleKey takes the pane keys before the list view sees them.
func handleKey(h HWND, vk uintptr) bool {
	// While copying, Esc must work wherever the keyboard focus is – after a
	// question box the focus can sit on the main window, not on a list.
	if job.running && vk == vkEsc {
		job.cancel()
		setText(statusLbl, tr("copy.cancelling"))
		return true
	}
	for _, q := range panes {
		if q != nil && h == q.pathEd {
			switch vk {
			case vkEsc:
				hidePathEdit(q)
				return true
			case vkReturn:
				goToTypedPath(q)
				return true
			}
			return false
		}
		if q != nil && h == q.filterEd {
			switch vk {
			case vkEsc:
				hideFilter(q)
				applyFilter(q)
				pSetFocus.Call(q.list)
				return true
			case vkReturn, vkDown:
				pSetFocus.Call(q.list)
				return true
			}
			return false
		}
	}
	i := paneOf(h)
	if i < 0 {
		return false
	}
	if job.running {
		switch vk {
		case vkEsc:
			job.cancel()
			setText(statusLbl, tr("copy.cancelling"))
			return true
		case vkF2, vkF5, vkF6, vkF7, vkF8, vkDelete, vkApps, vkH:
			setText(statusLbl, tr("copy.busy"))
			return true
		}
	}
	if panes[i].search != nil {
		ctrl := keyDown(vkCtrl)
		switch {
		case vk == vkF2, vk == vkF5, vk == vkF6, vk == vkF8, vk == vkDelete, vk == vkApps,
			vk == vkF7 && !keyDown(vkMenu), ctrl && (vk == vkC || vk == vkX || vk == vkV):
			setText(statusLbl, tr("search.noops"))
			return true
		case vk == vkBack:
			navigate(panes[i], panes[i].search.root, "")
			return true
		}
	}
	alt := keyDown(vkMenu)
	switch {
	case vk == vkF7 && alt:
		searchItems(panes[i])
		return true
	case vk == vkF1 && alt, vk == vkF2 && alt:
		k := 0
		if vk == vkF2 {
			k = 1
		}
		setActive(k)
		pSetFocus.Call(panes[k].list)
		driveMenu(panes[k])
		return true
	case vk == vkReturn && alt:
		properties(panes[i])
		return true
	case vk == vkF3 && !alt:
		viewItem(panes[i])
		return true
	case vk == vkF4 && !alt:
		editItem(panes[i])
		return true
	case vk == vkF9 && !alt && keyDown(vkShift):
		sshMenu(panes[i])
		return true
	case vk == vkF9 && !alt:
		terminal(panes[i])
		return true
	case vk == vkF10 && !alt && !keyDown(vkShift) && !keyDown(vkCtrl):
		pPostMessageW.Call(mainWnd, wmClose, 0, 0)
		return true
	case vk == vkA && keyDown(vkCtrl):
		selectAll(panes[i], true)
		return true
	case vk == 0x6D: // Num -
		selectAll(panes[i], false)
		return true
	case vk == 0x6A: // Num *
		invertSelection(panes[i])
		return true
	case vk == 0xDC && keyDown(vkCtrl): // Ctrl+\
		runCommand(cmdRoot)
		return true
	case alt && vk != vkLeft && vk != vkRight:
		return false // other Alt keys: menu mnemonics, Alt+F4 …
	case vk == vkTab && keyDown(vkCtrl):
		if keyDown(vkShift) {
			cycleTab(panes[i], -1)
		} else {
			cycleTab(panes[i], 1)
		}
		return true
	case vk == vkT && keyDown(vkCtrl):
		newTab(panes[i])
		return true
	case vk == vkW && keyDown(vkCtrl):
		closeTab(panes[i])
		return true
	case vk == vkL && keyDown(vkCtrl):
		showPathEdit(panes[i])
		return true
	case vk == vkF && keyDown(vkCtrl):
		showFilter(panes[i])
		return true
	case vk == vkEsc && panes[i].filter != "":
		hideFilter(panes[i])
		applyFilter(panes[i])
		return true
	case vk == vkD && keyDown(vkCtrl):
		bookmarkMenu(panes[i])
		return true
	case vk == vkLeft && keyDown(vkMenu):
		historyGo(panes[i], false)
		return true
	case vk == vkRight && keyDown(vkMenu):
		historyGo(panes[i], true)
		return true
	case vk == vkTab:
		other := 1 - i
		setActive(other)
		pSetFocus.Call(panes[other].list)
		return true
	case vk == vkBack:
		goUp(panes[i])
		return true
	case vk == vkR && keyDown(vkCtrl), vk == vkF5 && keyDown(vkCtrl):
		refresh(panes[i])
		return true
	case vk == vkF7:
		newFolder(panes[i])
		return true
	case vk == vkF2 && keyDown(vkShift):
		compareFolders()
		return true
	case vk == vkF2, vk == vkF6 && keyDown(vkShift):
		renameItem(panes[i])
		return true
	case (vk == vkF8 || vk == vkDelete) && keyDown(vkShift):
		purgeItems(panes[i])
		return true
	case vk == vkF8, vk == vkDelete:
		deleteItems(panes[i])
		return true
	case vk == vkF5:
		copyItems(panes[i])
		return true
	case vk == vkH && keyDown(vkCtrl):
		hashItems(panes[i])
		return true
	case vk == vkC && keyDown(vkCtrl):
		clipPut(panes[i], false)
		return true
	case vk == vkX && keyDown(vkCtrl):
		clipPut(panes[i], true)
		return true
	case vk == vkV && keyDown(vkCtrl):
		clipPaste(panes[i])
		return true
	case vk == vkF6:
		moveItems(panes[i])
		return true
	case vk == vkApps, vk == vkF10 && keyDown(vkShift):
		contextMenu(i)
		return true
	}
	return false
}

func paneOf(h HWND) int {
	for i, p := range panes {
		if p != nil && p.list == h {
			return i
		}
	}
	return -1
}

func wndProc(h HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmCreate:
		mainWnd = h
		if pGetDpiForWindow.Find() == nil {
			if d, _, _ := pGetDpiForWindow.Call(h); d != 0 {
				dpi = int(d)
			}
		}
		makeFont()
		create(h)
		return 0
	case wmSize:
		layout(int(lp&0xFFFF), int(lp>>16&0xFFFF))
		return 0
	case wmDpiChanged:
		dpi = int(wp >> 16 & 0xFFFF)
		makeFont()
		applyIcons()
		for _, c := range allControls() {
			send(c, wmSetFont, font, 1)
		}
		makeBoldFont() // the lists keep their own font
		r := (*[4]int32)(unsafe.Pointer(lp))
		pSetWindowPos.Call(h, 0, uintptr(r[0]), uintptr(r[1]), uintptr(r[2]-r[0]), uintptr(r[3]-r[1]), 0x14) // NOZORDER|NOACTIVATE
		return 0
	case wmNotify:
		return onNotify((*NMHDR)(unsafe.Pointer(lp)), lp)
	case wmMeasureItem:
		if measureMenuItem((*MEASUREITEMSTRUCT)(unsafe.Pointer(lp))) {
			return 1
		}
	case wmDrawItem:
		if drawMenuItem((*DRAWITEMSTRUCT)(unsafe.Pointer(lp))) || drawToolButton((*DRAWITEMSTRUCT)(unsafe.Pointer(lp))) {
			return 1
		}
	case wmMenuChar:
		if r, ok := menuChar(wp, lp); ok {
			return r
		}
	case wmCtlColorEdit, wmCtlColorStatic, wmCtlColorBtn:
		if br, ok := ctlColor(msg, wp, HWND(lp)); ok {
			return br
		}
	case wmCommand:
		if wp>>16 == 0 && lp != 0 { // STN_CLICKED on a path label → drive menu
			for k, q := range panes {
				if q != nil && HWND(lp) == q.label && !job.running {
					setActive(k)
					driveMenu(q)
					focusActive()
					return 0
				}
			}
		}
		if (lp == 0) && themeCommand(int(wp&0xFFFF)) {
			return 0
		}
		if id := int(wp & 0xFFFF); (lp == 0 || wp>>16 == 0) && id >= cmdOpen && id <= cmdAbout {
			runCommand(id) // menu item (lp == 0) or F-key button (BN_CLICKED)
			return 0
		}
		if wp>>16 == 0x0300 { // EN_CHANGE
			for _, q := range panes {
				if q != nil && HWND(lp) == q.filterEd {
					q.filter = getText(q.filterEd)
					applyFilter(q)
				}
			}
		}
		return 0
	case wmTimer:
		if wp == copyTimer {
			copyTick()
		}
		if wp == clTimer {
			cluckifyTick()
		}
		return 0
	case wmClose:
		saveState()
		if job.running { // never kill a copy mid-file: cancel, clean up, then close
			job.closeAfter = true
			job.cancel()
			setText(statusLbl, tr("copy.cancelling"))
			return 0
		}
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, uintptr(msg), wp, lp)
	return r
}

func makeFont() {
	if font != 0 {
		pDeleteObject.Call(font)
	}
	font, _, _ = pCreateFontW.Call(uintptr(int(-scale(12))), 0, 0, 0, 400, 0, 0, 0, 1, 0, 0, 5, 0,
		uintptr(unsafe.Pointer(u16("Segoe UI"))))
	makeBoldFont()
}

func allControls() []HWND {
	out := []HWND{statusLbl, hintLbl}
	for _, p := range panes {
		out = append(out, p.list, p.label, p.tabCtl, p.filterEd, p.footer)
	}
	out = append(out, fkeyBtns...)
	return out
}

func child(parent HWND, class string, style uintptr, ex uintptr, id int) HWND {
	h, _, _ := pCreateWindowExW.Call(ex, uintptr(unsafe.Pointer(u16(class))), 0,
		wsChild|wsVisible|style, 0, 0, 10, 10, parent, uintptr(id), 0, 0)
	send(h, wmSetFont, font, 1)
	return h
}

func create(h HWND) {
	for i := range panes {
		p := &pane{}
		p.tabCtl = child(h, "SysTabControl32", tcsFocusNever, 0, 400+i)
		p.label = child(h, "STATIC", ssNoPrefix|ssCenterImage|ssPathEllipsis|0x100, 0, 100+i) // SS_NOTIFY: click = drive menu
		p.filterEd = child(h, "EDIT", esAutoHScr, wsExClientEdge, 600+i)
		p.footer = child(h, "STATIC", ssNoPrefix|ssCenterImage|ssEndEllipsis, 0, 700+i)
		p.pathEd = child(h, "EDIT", esAutoHScr, wsExClientEdge, 800+i)
		pShowWindow.Call(p.pathEd, 0)
		pShowWindow.Call(p.filterEd, 0)
		p.list = child(h, "SysListView32", wsTabStop|lvsReport|lvsShowSelAlway|lvsOwnerData|0x40, wsExClientEdge, 200+i)
		send(p.list, lvmSetExtStyle, 0, lvsExFullRow|lvsExDoubleBuf|0x4000) // + LVS_EX_LABELTIP: full name on hover when cut off
		addColumn(p.list, 0, tr("col.name"), scale(300), false)
		addColumn(p.list, 1, tr("col.size"), scale(colSizeW), true)
		addColumn(p.list, 2, tr("col.date"), scale(colDateW), false)
		addColumn(p.list, 3, tr("col.attr"), scale(colAttrW), false)
		panes[i] = p
	}
	buildMenu(h)
	createFKeyBar(h)
	createToolbar(h)
	statusLbl = child(h, "STATIC", ssNoPrefix|ssCenterImage|ssEndEllipsis, 0, 300)
	hintLbl = child(h, "STATIC", ssNoPrefix|ssCenterImage|ssEndEllipsis|0x2, 0, 301) // SS_RIGHT
	setText(hintLbl, tr("hint"))
	pShowWindow.Call(hintLbl, 0) // the F-key bar replaces the key hint
	startCluckifyLamp(h)
	installSubclasses()

	home, err := os.UserHomeDir()
	if err != nil {
		home = `C:\`
	}
	loadState([2]string{home, `C:\`})
	makeBoldFont() // the list font from settings
	updateMenuChecks()
	applyTheme()
	setActive(0)
	pSetFocus.Call(panes[0].list)
}

func addColumn(list HWND, i int, title string, width int, right bool) {
	c := LVCOLUMNW{Mask: lvcfText | lvcfWidth | lvcfFmt, Cx: int32(width), Text: u16(title)}
	if right {
		c.Fmt = lvcfmtRgt
	}
	send(list, lvmInsertColumnW, uintptr(i), uintptr(unsafe.Pointer(&c)))
}

func layout(w, h int) {
	gap, lblH, stH, tabH, fkH, ftH := scale(6), scale(24), scale(24), scale(26), scale(26), scale(20)
	half := (w - 3*gap) / 2
	tbH := toolbarHeight()
	layoutToolbar(gap, gap/2)
	top := gap + tbH
	listH := h - tbH - tabH - lblH - stH - fkH - ftH - 4*gap
	for i, p := range panes {
		x := gap + i*(half+gap)
		move(p.tabCtl, x, top, half, tabH)
		move(p.label, x, top+tabH, half, lblH)
		move(p.filterEd, x, top+tabH, half, lblH)
		move(p.pathEd, x, top+tabH, half, lblH)
		move(p.list, x, top+tabH+lblH, half, listH)
		move(p.footer, x+scale(4), top+tabH+lblH+listH, half-scale(8), ftH)
		fitColumns(p)
	}
	fy := top + tabH + lblH + listH + ftH + gap
	layoutFKeyBar(gap, fy, w-2*gap, fkH)
	clW := 0
	if clLbl != 0 {
		if v, _, _ := pIsWindowVisible.Call(clLbl); v != 0 {
			clW = scale(340)
		}
		move(clLbl, w-gap-clW, h-stH-gap/2, clW, stH)
	}
	move(statusLbl, gap, h-stH-gap/2, w-2*gap-clW, stH)
}

func onNotify(hdr *NMHDR, lp uintptr) uintptr {
	for k, q := range panes {
		if q != nil && hdr.HwndFrom == q.tabCtl && hdr.Code == tcnSelChange {
			idx, _, _ := pSendMessageW.Call(q.tabCtl, tcmGetCurSel, 0, 0)
			setActive(k)
			switchTab(q, int(int32(idx)))
			pSetFocus.Call(q.list)
			return 0
		}
	}
	i := paneOf(hdr.HwndFrom)
	if i < 0 {
		return 0
	}
	if hdr.Code == nmCustomDraw {
		return customDraw(panes[i], lp)
	}
	p := panes[i]
	switch hdr.Code {
	case lvnGetDispInfo:
		di := (*NMLVDISPINFOW)(unsafe.Pointer(lp))
		if di.Item.Mask&lvifText != 0 && int(di.Item.Item) < len(p.entries) {
			writeText(di.Item.Text, di.Item.TextMax, cell(p.entries[di.Item.Item], int(di.Item.SubItem)))
		}
		if di.Item.Mask&lvifImage != 0 && int(di.Item.Item) < len(p.entries) {
			di.Item.Image = int32(icons.Index(icons.For(p.entries[di.Item.Item])))
		}
	case lvnODFindItem:
		return uintptr(findItem(p, (*NMLVFINDITEMW)(unsafe.Pointer(lp))))
	case nmReturn, nmDblClk:
		open(p)
	case lvnColumnClick:
		sortColumn(int(*(*int32)(unsafe.Pointer(lp + 28)))) // NMLISTVIEW.iSubItem
	case nmRClick:
		setActive(i)
		contextMenu(i)
	case nmSetFocus:
		setActive(i)
	case lvnItemChanged:
		if i == active {
			updateStatus()
		} else {
			updateFooter(p)
		}
	}
	return 0
}

func cell(e listing.Entry, col int) string {
	switch col {
	case 0:
		return listing.Visible(e.Name)
	case 1:
		switch e.Kind {
		case listing.Up:
			return tr("up")
		case listing.Drive:
			return tr("drive")
		case listing.Dir:
			return tr("dir")
		case listing.Link:
			if e.LinkTo {
				return tr("linkdir")
			}
			return tr("link")
		}
		return listing.FormatSize(e.Size)
	case 2:
		if e.Mod.IsZero() {
			return ""
		}
		return e.Mod.Format("2006-01-02 15:04")
	case 3:
		return e.Attr
	}
	return ""
}

// navigate shows path in p and selects the entry named sel (or the first).
func navigate(p *pane, path, sel string) bool {
	p.search = nil // any folder view ends a search result view
	var es []listing.Entry
	if path == "" {
		es = listing.Drives()
	} else {
		var err error
		es, err = listing.Read(path)
		if err != nil {
			msgBox(mainWnd, errText("err.read", path, err), "CluckingFiles", mbOK|mbIconError)
			return false
		}
	}
	old := p.path
	if !strings.EqualFold(old, path) && p.filter != "" {
		hideFilter(p) // a new folder starts unfiltered
	}
	if cfg.SortKey != 0 || cfg.SortDesc {
		listing.SortBy(es, listing.SortKey(cfg.SortKey), cfg.SortDesc)
	}
	p.path, p.all = path, es
	es = filtered(p)
	p.entries = es
	afterNav(p, old)
	send(p.list, lvmSetItemCount, uintptr(len(es)), 0)
	fitColumns(p) // a scroll bar may have come or gone
	pInvalidateRect.Call(p.list, 0, 1)
	idx := 0
	for j, e := range es {
		if sel != "" && strings.EqualFold(e.Name, sel) {
			idx = j
			break
		}
	}
	selectOnly(p.list, idx)
	updateLabels()
	updateStatus()
	return true
}

// refresh re-reads the folder; if it is gone, it walks up to the nearest
// folder that still exists and says so.
func refresh(p *pane) {
	sel := ""
	if i := focused(p.list); i >= 0 && i < len(p.entries) {
		sel = p.entries[i].Name
	}
	path := p.path
	for path != "" {
		if _, err := os.Stat(path); err == nil {
			break
		}
		path = listing.Parent(path)
	}
	if path != p.path {
		setText(statusLbl, fmt.Sprintf(tr("err.notfound"), p.path, nameOrDrives(path)))
		navigate(p, path, "")
		return
	}
	navigate(p, path, sel)
}

func nameOrDrives(p string) string {
	if p == "" {
		return tr("drives")
	}
	return p
}

func goUp(p *pane) {
	if p.path == "" {
		return
	}
	parent := listing.Parent(p.path)
	child := listing.BaseName(p.path)
	if parent == "" {
		child = strings.TrimRight(p.path, `\`) + `\`
	}
	navigate(p, parent, child)
}

func open(p *pane) {
	if p.search != nil {
		openResult(p)
		return
	}
	i := focused(p.list)
	if i < 0 || i >= len(p.entries) {
		return
	}
	e := p.entries[i]
	switch {
	case e.Kind == listing.Up:
		goUp(p)
	case e.Kind == listing.Drive:
		navigate(p, e.Name, "")
	case e.IsContainer():
		navigate(p, listing.Join(p.path, e.Name), "")
	default:
		full := listing.Join(p.path, e.Name)
		if listing.IsProgram(e.Name) {
			// Decision 2026-12-18: Enter runs programs after a question. The
			// "don't ask again" checkbox needs settings storage (next build).
			if msgBox(mainWnd, fmt.Sprintf(tr("run.q"), listing.Visible(full)), tr("run.title"), mbYesNo|mbIconQuestion) != idYes {
				return
			}
		}
		if err := shellOpen(mainWnd, full); err != nil {
			msgBox(mainWnd, errText("err.open", full, err), "CluckingFiles", mbOK|mbIconError)
		}
	}
}

func setActive(i int) {
	if active == i {
		updateLabels()
		return
	}
	active = i
	updateLabels()
	updateStatus()
}

func updateLabels() {
	for i, p := range panes {
		if p == nil {
			continue
		}
		mark := "   "
		if i == active {
			mark = "▶ "
		}
		if p.search != nil {
			setText(p.label, mark+fmt.Sprintf(tr("search.label"), listing.Visible(p.search.query), p.search.root, len(p.entries)-1))
			continue
		}
		setText(p.label, mark+nameOrDrives(p.path))
	}
	if curTheme != nil { // active-pane colours: label, tab underline, selection
		for _, p := range panes {
			if p != nil {
				pInvalidateRect.Call(p.label, 0, 1)
				pInvalidateRect.Call(p.tabCtl, 0, 1)
				pInvalidateRect.Call(p.list, 0, 0)
			}
		}
	}
}

func updateStatus() {
	p := panes[active]
	if p == nil {
		return
	}
	dirs, files := 0, 0
	var size int64
	for _, e := range p.entries {
		switch {
		case e.Kind == listing.File:
			files++
			size += e.Size
		case e.Kind != listing.Up:
			dirs++
		}
	}
	_, _, _ = dirs, files, size // counts are shown in the pane footers
	s := ""
	if p.filter != "" {
		s = fmt.Sprintf(tr("filter.status"), listing.Visible(p.filter), len(p.entries)-countUp(p.entries), len(p.all)-countUp(p.all))
	}
	updateFooters()
	if i := focused(p.list); i >= 0 && i < len(p.entries) && p.entries[i].Kind == listing.Link {
		if t := listing.LinkTarget(listing.Join(p.path, p.entries[i].Name)); t != "" {
			s += "   " + fmt.Sprintf(tr("linkto"), t)
		}
	}
	setText(statusLbl, s)
}

// errText is a plain-language message in the UI language, with Windows'
// own error text as a detail line.
func errText(key, path string, err error) string {
	why := map[listing.Reason]string{
		listing.ReasonDenied:   "why.denied",
		listing.ReasonNotFound: "why.notfound",
		listing.ReasonNotReady: "why.notready",
		listing.ReasonOther:    "why.other",
	}[listing.Why(err)]
	return fmt.Sprintf(tr(key), listing.Visible(path)) + "\n" + tr(why) + "\n\n" + fmt.Sprintf(tr("detail"), err)
}

func focused(list HWND) int {
	return int(int32(send(list, lvmGetNextItem, ^uintptr(0), lvniFocused)))
}

func selectOnly(list HWND, i int) {
	clear := LVITEMW{StateMask: lvisSelected | lvisFocused}
	send(list, lvmSetItemState, ^uintptr(0), uintptr(unsafe.Pointer(&clear)))
	it := LVITEMW{StateMask: lvisSelected | lvisFocused, State: lvisSelected | lvisFocused}
	send(list, lvmSetItemState, uintptr(i), uintptr(unsafe.Pointer(&it)))
	send(list, lvmEnsureVisible, uintptr(i), 0)
}

// findItem answers type-to-find in an owner-data list: the next entry whose
// name starts with the typed text, wrapping around.
func findItem(p *pane, f *NMLVFINDITEMW) int {
	if f.Info.Flags&lvfiString == 0 || f.Info.Text == nil || len(p.entries) == 0 {
		return -1
	}
	want := strings.ToLower(ptrString(f.Info.Text, 260))
	n := len(p.entries)
	start := int(f.Start)
	if start < 0 || start >= n {
		start = 0
	}
	for k := 0; k < n; k++ {
		j := (start + k) % n
		if strings.HasPrefix(strings.ToLower(p.entries[j].Name), want) {
			return j
		}
	}
	return -1
}

// ---- M1b-1: new folder and rename ----

// refreshOthers refreshes every other pane that shows p's folder or a folder
// inside it – a deleted or renamed folder must not stay on screen as if it
// still existed. refresh walks up to the nearest folder that exists and says so.
func refreshOthers(p *pane) {
	base := strings.ToLower(strings.TrimRight(p.path, `\`)) + `\`
	for _, q := range panes {
		if q == p || q.path == "" {
			continue
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimRight(q.path, `\`))+`\`, base) {
			refresh(q)
		}
	}
}

func afterChange(p *pane, sel string) {
	navigate(p, p.path, sel)
	refreshOthers(p)
}

func newFolder(p *pane) {
	defer focusActive()
	if p.path == "" {
		setText(statusLbl, tr("ops.nodrive"))
		return
	}
	name := tr("ops.newname")
	for {
		var ok bool
		name, ok = askName(mainWnd, tr("ops.newtitle"), fmt.Sprintf(tr("ops.newprompt"), listing.Visible(p.path)), name, 0)
		if !ok {
			return
		}
		if _, err := ops.NewFolder(p.path, name); err != nil {
			msgBox(mainWnd, opErr(name, err), tr("ops.newtitle"), mbOK|mbIconWarning)
			continue
		}
		afterChange(p, name)
		return
	}
}

func renameItem(p *pane) {
	defer focusActive()
	i := focused(p.list)
	if p.path == "" || i < 0 || i >= len(p.entries) {
		return
	}
	e := p.entries[i]
	if e.Kind == listing.Up || e.Kind == listing.Drive {
		return
	}
	sel := 0
	if e.Kind == listing.File {
		if dot := strings.LastIndexByte(e.Name, '.'); dot > 0 {
			sel = len(syscall.StringToUTF16(e.Name[:dot])) - 1
		}
	}
	name := e.Name
	for {
		var ok bool
		name, ok = askName(mainWnd, tr("ops.rentitle"), fmt.Sprintf(tr("ops.renprompt"), listing.Visible(e.Name)), name, sel)
		if !ok || name == e.Name {
			return
		}
		if err := ops.Rename(p.path, e.Name, name); err != nil {
			msgBox(mainWnd, opErr(name, err), tr("ops.rentitle"), mbOK|mbIconWarning)
			sel = 0
			continue
		}
		afterChange(p, name)
		return
	}
}

// opErr explains in plain language why nothing was changed.
func opErr(name string, err error) string {
	var ne *ops.NameError
	switch {
	case errors.As(err, &ne):
		return fmt.Sprintf(tr("ops.badname"), listing.Visible(name)) + "\n" + tr(fmt.Sprintf("name.%d", ne.Problem))
	case errors.Is(err, ops.ErrExists):
		return fmt.Sprintf(tr("ops.exists"), listing.Visible(name))
	}
	return errText("ops.failed", name, err)
}

func contextMenu(i int) {
	p := panes[i]
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	hasItem := false
	if f := focused(p.list); p.path != "" && f >= 0 && f < len(p.entries) {
		k := p.entries[f].Kind
		hasItem = k != listing.Up && k != listing.Drive
	}
	add := func(id int, key string, on bool) {
		flags := uintptr(mfString)
		if !on {
			flags |= mfGrayed
		}
		pAppendMenuW.Call(menu, flags, uintptr(id), uintptr(unsafe.Pointer(u16(tr(key)))))
	}
	add(1, "menu.open", hasItem)
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	add(2, "menu.copy", hasItem)
	add(3, "menu.move", hasItem)
	add(4, "menu.paste", p.path != "" && clipHasFiles())
	add(5, "menu.delete", hasItem)
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	add(6, "menu.rename", hasItem)
	add(7, "menu.newfolder", p.path != "")
	add(9, "menu.hash", hasItem)
	isExe := false
	if f := focused(p.list); hasItem && f >= 0 && f < len(p.entries) {
		isExe = strings.EqualFold(filepath.Ext(p.entries[f].Name), ".exe")
	}
	add(10, "m.proxy", isExe)
	add(8, "menu.props", false)
	var pt POINT
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightButton, uintptr(pt.X), uintptr(pt.Y), 0, mainWnd, 0)
	switch cmd {
	case 1:
		open(p)
	case 2:
		copyItems(p)
	case 3:
		moveItems(p)
	case 4:
		clipPaste(p)
	case 5:
		deleteItems(p)
	case 9:
		hashItems(p)
	case 10:
		startViaProxy(p)
	case 6:
		renameItem(p)
	case 7:
		newFolder(p)
	}
}

// ---- M1b-2: delete to the Recycle Bin ----

// selectedNames returns the selected entries (or the focused one), never
// ".." or a drive.
func selectedNames(p *pane) []string {
	var out []string
	i := -1
	for {
		i = int(int32(send(p.list, lvmGetNextItem, uintptr(i), lvniSelected)))
		if i < 0 {
			break
		}
		if i < len(p.entries) && p.entries[i].Kind != listing.Up && p.entries[i].Kind != listing.Drive {
			out = append(out, p.entries[i].Name)
		}
	}
	if len(out) == 0 {
		if f := focused(p.list); f >= 0 && f < len(p.entries) && p.entries[f].Kind != listing.Up && p.entries[f].Kind != listing.Drive {
			out = append(out, p.entries[f].Name)
		}
	}
	return out
}

func deleteItems(p *pane) {
	defer focusActive()
	if p.path == "" {
		return
	}
	names := selectedNames(p)
	if len(names) == 0 {
		return
	}
	plan := ops.PlanDelete(p.path, names)
	if len(plan.TooLong) > 0 {
		msgBox(mainWnd, fmt.Sprintf(tr("del.toolong"), listing.Visible(plan.TooLong[0])), tr("del.title"), mbOK|mbIconWarning)
		return
	}
	if !ops.HasRecycleBin(p.path) {
		msgBox(mainWnd, tr("del.nobin"), tr("del.title"), mbOK|mbIconWarning)
		return
	}
	var what string
	if len(names) == 1 {
		what = "“" + listing.Visible(names[0]) + "”"
	} else {
		what = fmt.Sprintf(tr("del.nitems"), len(names))
	}
	q := fmt.Sprintf(tr("del.q"), what)
	if plan.Dirs > 0 || len(names) > 1 {
		atLeast := ""
		if plan.Partial {
			atLeast = tr("del.atleast")
		}
		q += "\n\n" + atLeast + fmt.Sprintf(tr("del.totals"), plan.Files, plan.Dirs, listing.FormatSize(plan.Bytes))
	}
	if plan.Links > 0 {
		q += "\n" + fmt.Sprintf(tr("del.links"), plan.Links)
	}
	if len(names) > 1 {
		q += "\n"
		for k, n := range names {
			if k == 8 {
				q += "\n…"
				break
			}
			q += "\n  " + listing.Visible(n)
		}
	}
	if msgBox(mainWnd, q, tr("del.title"), mbYesNo|mbIconQuestion) != idYes {
		return
	}
	idx := focused(p.list)
	err := ops.Recycle(mainWnd, plan)
	switch {
	case err == nil:
		setText(statusLbl, fmt.Sprintf(tr("del.done"), what))
	case errors.Is(err, ops.ErrAborted):
		setText(statusLbl, tr("del.aborted"))
	case errors.Is(err, ops.ErrNoRecycleBin):
		msgBox(mainWnd, tr("del.nobin"), tr("del.title"), mbOK|mbIconWarning)
	default:
		msgBox(mainWnd, tr("del.failed")+"\n\n"+fmt.Sprintf(tr("detail"), err), tr("del.title"), mbOK|mbIconError)
	}
	navigate(p, p.path, "")
	if idx >= len(p.entries) {
		idx = len(p.entries) - 1
	}
	if idx >= 0 {
		selectOnly(p.list, idx)
	}
	refreshOthers(p)
}

// ---- M1b-3: copy ----

const copyTimer = 7

var job struct {
	running    bool
	move       bool
	purge      bool
	purgeRes   ops.PurgeResult
	purgeTotal int
	purgeDir   *pane
	closeAfter bool
	cancel     context.CancelFunc
	prog       *ops.Progress
	plan       ops.CopyPlan
	done       chan copyDone
	dst        *pane
	// generic jobs (checksum …): the worker sends back the function that
	// shows the result; progress says what to put in the status line.
	generic  bool
	genDone  chan func()
	progress func() string
}

type copyDone struct {
	r   ops.MoveResult // for a copy only the CopyResult part is filled
	err error
}

func copyItems(p *pane) { transfer(p, false) }
func moveItems(p *pane) { transfer(p, true) }

// transfer copies or moves the selection to the other pane's folder.
func transfer(p *pane, move bool) {
	defer focusActive()
	if p.path == "" || job.running {
		return
	}
	var dst *pane
	for _, q := range panes {
		if q != p {
			dst = q
		}
	}
	if dst == nil || dst.path == "" {
		setText(statusLbl, tr("copy.nodst"))
		return
	}
	names := selectedNames(p)
	if len(names) == 0 {
		return
	}
	runTransfer(p.path, names, dst, move)
}

// runTransfer plans, asks and starts a copy or move of names in srcDir to
// dst's folder. Used by F5/F6 and by Ctrl+V.
func runTransfer(srcDir string, names []string, dst *pane, move bool) {
	defer focusActive()
	plan, err := ops.PlanCopy(srcDir, dst.path, names)
	if err != nil {
		if errors.Is(err, ops.ErrIntoItself) {
			msgBox(mainWnd, tr("copy.itself"), tr(kind("copy.title", move)), mbOK|mbIconWarning)
		} else {
			msgBox(mainWnd, errText("copy.failed", dst.path, err), tr(kind("copy.title", move)), mbOK|mbIconWarning)
		}
		return
	}
	what := "“" + listing.Visible(names[0]) + "”"
	if len(names) > 1 {
		what = fmt.Sprintf(tr("del.nitems"), len(names))
	}
	q := fmt.Sprintf(tr(kind("copy.q", move)), what, listing.Visible(dst.path))
	atLeast := ""
	if plan.Partial {
		atLeast = tr("del.atleast")
	}
	q += "\n\n" + atLeast + fmt.Sprintf(tr("del.totals"), plan.Files, plan.Dirs, listing.FormatSize(plan.Bytes))
	if plan.Links > 0 {
		q += "\n" + fmt.Sprintf(tr(kind("copy.links", move)), plan.Links)
	}
	mode := ops.ConflictSkip
	if len(plan.Conflicts) == 0 {
		if askChoice(mainWnd, tr(kind("copy.title", move)), q, []string{tr(kind("btn.copy", move)), tr("cancel")}) != 0 {
			return
		}
	} else {
		list := ""
		for k, n := range plan.Conflicts {
			if k == 6 {
				list += "\n  …"
				break
			}
			list += "\n  " + listing.Visible(n)
		}
		q += "\n\n" + fmt.Sprintf(tr("copy.conflict"), len(plan.Conflicts)) + list
		switch askChoice(mainWnd, tr(kind("copy.title", move)), q, []string{tr("btn.skip"), tr("btn.keepboth"), tr("cancel")}) {
		case 0:
			mode = ops.ConflictSkip
		case 1:
			mode = ops.ConflictKeepBoth
		default:
			return
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	job.purge = false
	job.running, job.move, job.closeAfter, job.cancel, job.plan, job.dst = true, move, false, cancel, plan, dst
	job.prog = &ops.Progress{}
	job.done = make(chan copyDone, 1)
	go func(prog *ops.Progress, done chan copyDone) {
		var d copyDone
		if move {
			d.r, d.err = ops.Move(ctx, plan, mode, prog)
		} else {
			d.r.CopyResult, d.err = ops.Copy(ctx, plan, mode, prog)
		}
		done <- d
	}(job.prog, job.done)
	pSetTimer.Call(mainWnd, copyTimer, 200, 0)
	copyTick()
}

func copyTick() {
	if job.generic {
		select {
		case finish := <-job.genDone:
			pKillTimer.Call(mainWnd, copyTimer)
			job.running, job.generic = false, false
			job.cancel()
			finish()
			if job.closeAfter {
				pDestroyWindow.Call(mainWnd)
			}
		default:
			setText(statusLbl, job.progress())
		}
		return
	}
	select {
	case d := <-job.done:
		pKillTimer.Call(mainWnd, copyTimer)
		job.running = false
		job.cancel()
		if job.purge {
			finishPurge(d.err)
		} else {
			finishCopy(d)
		}
		if job.closeAfter {
			pDestroyWindow.Call(mainWnd)
		}
		return
	default:
	}
	if job.purge {
		setText(statusLbl, fmt.Sprintf(tr("purge.progress"), job.prog.Files.Load(), job.purgeTotal))
		return
	}
	pct := 100
	if job.plan.Bytes > 0 {
		pct = int(job.prog.Bytes.Load() * 100 / job.plan.Bytes)
	}
	cur, _ := job.prog.Current.Load().(string)
	setText(statusLbl, fmt.Sprintf(tr(kind("copy.progress", job.move)), pct, job.prog.Files.Load(), job.plan.Files, listing.Visible(cur)))
}

func finishCopy(d copyDone) {
	defer focusActive()
	mr := d.r
	r := mr.CopyResult
	msg := fmt.Sprintf(tr("copy.done"), r.Copied)
	if job.move {
		msg = fmt.Sprintf(tr("move.done"), mr.Renamed+r.Copied)
	}
	if errors.Is(d.err, ops.ErrCancelled) {
		msg = fmt.Sprintf(tr(kind("copy.cancelled", job.move)), r.Copied)
	}
	if len(mr.SourceLeft) > 0 {
		msg += " · " + fmt.Sprintf(tr("move.left"), len(mr.SourceLeft))
	}
	if len(r.Skipped) > 0 {
		msg += " · " + fmt.Sprintf(tr("copy.skipped"), len(r.Skipped))
	}
	if len(r.Renamed) > 0 {
		msg += " · " + fmt.Sprintf(tr("copy.renamed"), len(r.Renamed))
	}
	if len(r.LinksSkipped) > 0 {
		msg += " · " + fmt.Sprintf(tr("copy.linksskipped"), len(r.LinksSkipped))
	}
	navigate(job.dst, job.dst.path, "")
	refreshOthers(job.dst)
	if job.move {
		for _, q := range panes { // every pane showing the source folder (or inside it)
			if q != job.dst && q.path != "" && strings.HasPrefix(strings.ToLower(q.path)+`\`, strings.ToLower(strings.TrimRight(job.plan.SrcDir, `\`))+`\`) {
				refresh(q)
			}
		}
	}
	setText(statusLbl, msg)
	if len(r.Errors) > 0 {
		list := ""
		for k, e := range r.Errors {
			if k == 8 {
				list += "\n…"
				break
			}
			list += "\n" + listing.Visible(e)
		}
		msgBox(mainWnd, msg+"\n\n"+fmt.Sprintf(tr("copy.errors"), len(r.Errors))+list, tr(kind("copy.title", job.move)), mbOK|mbIconWarning)
	}
}

// focusActive puts the keyboard back on the active pane's list. Called after
// question boxes, which otherwise leave the focus on the main window so that
// F-keys and Esc seem to do nothing.
func focusActive() {
	if active >= 0 && active < len(panes) {
		pSetFocus.Call(panes[active].list)
	}
}

// kind picks the move variant of a copy text ("copy.q" → "move.q").
func kind(key string, move bool) string {
	if move {
		if i := strings.IndexByte(key, '.'); i >= 0 {
			return "move" + key[i:]
		}
	}
	return key
}

// ---- permanent delete (Shift+F8 / Shift+Delete) ----

func purgeItems(p *pane) {
	defer focusActive()
	if p.path == "" || job.running {
		return
	}
	names := selectedNames(p)
	if len(names) == 0 {
		return
	}
	plan := ops.PlanDelete(p.path, names)
	what := "“" + listing.Visible(names[0]) + "”"
	if len(names) > 1 {
		what = fmt.Sprintf(tr("del.nitems"), len(names))
	}
	atLeast := ""
	if plan.Partial {
		atLeast = tr("del.atleast")
	}
	q := fmt.Sprintf(tr("purge.q"), what) + "\n\n" + atLeast + fmt.Sprintf(tr("del.totals"), plan.Files, plan.Dirs, listing.FormatSize(plan.Bytes))
	if plan.Links > 0 {
		q += "\n" + fmt.Sprintf(tr("del.links"), plan.Links)
	}
	if len(names) > 1 {
		q += "\n"
		for k, n := range names {
			if k == 8 {
				q += "\n…"
				break
			}
			q += "\n  " + listing.Visible(n)
		}
	}
	q += "\n\n" + tr("purge.warn")
	// The safe button is first: Enter, Esc and the close box all cancel.
	if askChoiceSafe(mainWnd, tr("purge.title"), q, []string{tr("cancel"), tr("purge.btn")}, 0) != 1 {
		setText(statusLbl, tr("purge.none"))
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	job.running, job.purge, job.move, job.closeAfter, job.cancel = true, true, false, false, cancel
	job.prog = &ops.Progress{}
	job.purgeTotal = plan.Files
	job.purgeDir = p
	job.done = make(chan copyDone, 1)
	go func(prog *ops.Progress, done chan copyDone) {
		r, err := ops.DeletePermanent(ctx, plan, prog)
		job.purgeRes = r
		done <- copyDone{err: err}
	}(job.prog, job.done)
	pSetTimer.Call(mainWnd, copyTimer, 200, 0)
	copyTick()
}

func finishPurge(err error) {
	defer focusActive()
	r := job.purgeRes
	msg := fmt.Sprintf(tr("purge.done"), r.Files, r.Dirs)
	if errors.Is(err, ops.ErrCancelled) {
		msg = fmt.Sprintf(tr("purge.cancelled"), r.Files)
	}
	if r.Links > 0 {
		msg += " · " + fmt.Sprintf(tr("purge.links"), r.Links)
	}
	p := job.purgeDir
	idx := focused(p.list)
	navigate(p, p.path, "")
	if idx >= len(p.entries) {
		idx = len(p.entries) - 1
	}
	if idx >= 0 {
		selectOnly(p.list, idx)
	}
	refreshOthers(p)
	setText(statusLbl, msg)
	if len(r.Errors) > 0 {
		list := ""
		for k, e := range r.Errors {
			if k == 8 {
				list += "\n…"
				break
			}
			list += "\n" + listing.Visible(e)
		}
		msgBox(mainWnd, msg+"\n\n"+fmt.Sprintf(tr("purge.errors"), len(r.Errors))+list, tr("purge.title"), mbOK|mbIconWarning)
	}
}

// ---- M2: quick filter (Ctrl+F) ----

func countUp(es []listing.Entry) int {
	if len(es) > 0 && es[0].Kind == listing.Up {
		return 1
	}
	return 0
}

// filtered returns p.all reduced by the filter; ".." always stays.
func filtered(p *pane) []listing.Entry {
	if p.filter == "" && !cfg.HideHidden {
		return p.all
	}
	out := make([]listing.Entry, 0, len(p.all))
	for _, e := range p.all {
		if cfg.HideHidden && e.Kind != listing.Up && e.Kind != listing.Drive && strings.ContainsRune(e.Attr, 'H') {
			continue
		}
		if e.Kind == listing.Up || listing.Match(e.Name, p.filter) {
			out = append(out, e)
		}
	}
	return out
}

func applyFilter(p *pane) {
	sel := ""
	if i := focused(p.list); i >= 0 && i < len(p.entries) {
		sel = p.entries[i].Name
	}
	p.entries = filtered(p)
	send(p.list, lvmSetItemCount, uintptr(len(p.entries)), 0)
	fitColumns(p) // a scroll bar may have come or gone
	pInvalidateRect.Call(p.list, 0, 1)
	idx, found := 0, false
	for j, e := range p.entries {
		if e.Name == sel {
			idx, found = j, true
			break
		}
	}
	if !found && p.filter != "" && countUp(p.entries) == 1 && len(p.entries) > 1 {
		idx = 1 // first real match
	}
	if len(p.entries) > 0 {
		selectOnly(p.list, idx)
	}
	updateStatus()
}

func showFilter(p *pane) {
	pShowWindow.Call(p.label, 0)
	pShowWindow.Call(p.filterEd, 5)
	setText(p.filterEd, p.filter)
	pSetFocus.Call(p.filterEd)
	send(p.filterEd, emSetSel, 0, ^uintptr(0))
	setText(statusLbl, tr("filter.hint"))
}

func hideFilter(p *pane) {
	p.filter = ""
	setText(p.filterEd, "")
	pShowWindow.Call(p.filterEd, 0)
	pShowWindow.Call(p.label, 5)
}

func getText(h HWND) string {
	n, _, _ := pGetWindowTextLenW.Call(h)
	buf := make([]uint16, n+1)
	pGetWindowTextW.Call(h, uintptr(unsafe.Pointer(&buf[0])), n+1)
	return syscall.UTF16ToString(buf)
}

// Column widths (96 dpi). The name column takes all the rest, measured from
// the list's real client width, so it grows when there is no scroll bar.
const (
	colSizeW = 100
	colDateW = 120
	colAttrW = 42
)

func fitColumns(p *pane) {
	if p == nil || p.list == 0 {
		return
	}
	var r [4]int32
	pGetClientRect.Call(p.list, uintptr(unsafe.Pointer(&r)))
	w := int(r[2]) - scale(colSizeW) - scale(colDateW) - scale(colAttrW) - scale(2)
	send(p.list, lvmSetColumnWidth, 0, uintptr(max(scale(120), w)))
}

// ---- per-pane footer ----

func updateFooters() {
	for _, p := range panes {
		updateFooter(p)
	}
}

func updateFooter(p *pane) {
	if p == nil || p.footer == 0 {
		return
	}
	dirs, files := 0, 0
	var size int64
	for _, e := range p.entries {
		switch {
		case e.Kind == listing.File:
			files++
			size += e.Size
		case e.Kind != listing.Up:
			dirs++
		}
	}
	s := fmt.Sprintf(tr("foot.count"), files, listing.FormatSize(size), dirs)
	n, selSize, selDirs := 0, int64(0), 0
	for i := int(int32(send(p.list, lvmGetNextItem, ^uintptr(0), 2))); i >= 0 && i < len(p.entries); i = int(int32(send(p.list, lvmGetNextItem, uintptr(i), 2))) {
		e := p.entries[i]
		if e.Kind == listing.Up {
			continue
		}
		n++
		if e.Kind == listing.File {
			selSize += e.Size
		} else {
			selDirs++
		}
	}
	switch {
	case n > 0 && selDirs == n: // only folders: a size of "0 B" would mislead
		s += " · " + fmt.Sprintf(tr("foot.seldironly"), n)
	case n > 0:
		s += " · " + fmt.Sprintf(tr("foot.sel"), n, listing.FormatSize(selSize))
		if selDirs > 0 {
			s += fmt.Sprintf(tr("foot.seldirs"), selDirs)
		}
	}
	if f := freeSpace(p.path); f != "" {
		s += " · " + f
	}
	setText(p.footer, s)
}

// ---- Ctrl+L: type or paste a path ----

func showPathEdit(p *pane) {
	if p.search != nil || job.running {
		return
	}
	hideFilterIfShown(p)
	pShowWindow.Call(p.label, 0)
	pShowWindow.Call(p.pathEd, 5)
	setText(p.pathEd, p.path)
	pSetFocus.Call(p.pathEd)
	send(p.pathEd, emSetSel, 0, ^uintptr(0))
	setText(statusLbl, tr("path.hint"))
}

func hideFilterIfShown(p *pane) {
	if v, _, _ := pIsWindowVisible.Call(p.filterEd); v != 0 {
		hideFilter(p)
		applyFilter(p)
	}
}

func hidePathEdit(p *pane) {
	pShowWindow.Call(p.pathEd, 0)
	pShowWindow.Call(p.label, 5)
	pSetFocus.Call(p.list)
	updateStatus()
}

// goToTypedPath opens a typed folder; a typed file opens its folder with the
// file selected. Quotes from "Copy as path" are removed. Nothing is run.
func goToTypedPath(p *pane) {
	t := strings.TrimSpace(getText(p.pathEd))
	t = strings.Trim(t, "\"")
	if t == "" {
		hidePathEdit(p)
		return
	}
	t = expandPercent(t) // %USERPROFILE% → its value; "$" in names is left alone
	if len(t) == 2 && t[1] == ':' {
		t += `\`
	}
	st, err := os.Stat(t)
	if err != nil {
		msgBox(mainWnd, errText("path.bad", t, err), tr("path.title"), mbOK|mbIconWarning)
		pSetFocus.Call(p.pathEd)
		return
	}
	dir, sel := t, ""
	if !st.IsDir() {
		dir, sel = filepath.Dir(t), filepath.Base(t)
	}
	hidePathEdit(p)
	navigate(p, dir, sel)
}

// expandPercent replaces %NAME% with the environment variable's value when it
// exists; anything else (including a lone % or $) stays as typed.
func expandPercent(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '%')
		if i < 0 {
			break
		}
		j := strings.IndexByte(s[i+1:], '%')
		if j < 0 {
			break
		}
		name := s[i+1 : i+1+j]
		if v, ok := os.LookupEnv(name); ok && name != "" {
			b.WriteString(s[:i])
			b.WriteString(v)
			s = s[i+2+j:]
			continue
		}
		b.WriteString(s[:i+1])
		s = s[i+1:]
	}
	b.WriteString(s)
	return b.String()
}
