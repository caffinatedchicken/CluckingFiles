package main

import (
	"fmt"
	"github.com/caffinatedchicken/CluckingFiles/internal/settings"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
	"github.com/caffinatedchicken/CluckingFiles/internal/version"
)

// ---- Classic Commander UI, stage 1: menu bar, function-key bar, commands ----
//
// Every menu item and F-key button runs a command id through runCommand, the
// same code the keyboard uses. Items that do not exist yet are shown greyed
// with "(coming)" – never as if they worked.

const (
	cmdOpen = 1000 + iota
	cmdView
	cmdEdit
	cmdRename
	cmdMultiRename
	cmdCopy
	cmdMove
	cmdNewFolder
	cmdDelete
	cmdPurge
	cmdProps
	cmdHash
	cmdExit
	cmdSelAll
	cmdSelNone
	cmdSelInvert
	cmdCut
	cmdCopyClip
	cmdPaste
	cmdSortName
	cmdSortExt
	cmdSortSize
	cmdSortDate
	cmdSortDesc
	cmdHidden
	cmdRefresh
	cmdFilter
	cmdBack
	cmdForward
	cmdParent
	cmdRoot
	cmdDrive
	cmdBookmarks
	cmdNewTab
	cmdCloseTab
	cmdDupTab
	cmdNextTab
	cmdPrevTab
	cmdLockTab
	cmdRenameTab
	cmdSearch
	cmdCompare
	cmdSync
	cmdArchive
	cmdVerify
	cmdTerminal
	cmdNetwork
	cmdSettings
	cmdAppearance
	cmdToolbar
	cmdKeys
	cmdClLamp
	cmdToolbarShow
	cmdProxy
	cmdSSH
	cmdDocs
	cmdAbout
)

var (
	menuBar              uintptr
	fkeyBtns             []HWND
	pCreateMenu          = user32.NewProc("CreateMenu")
	pSetMenu             = user32.NewProc("SetMenu")
	pCheckMenuItem       = user32.NewProc("CheckMenuItem")
	pGetSubMenu          = user32.NewProc("GetSubMenu")
	pInsertMenuW         = user32.NewProc("InsertMenuW")
	pDrawMenuBar         = user32.NewProc("DrawMenuBar")
	pPostMessageW        = user32.NewProc("PostMessageW")
	pShellExecuteExW     = syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteExW")
	pGetDiskFreeSpaceExW = kernel32.NewProc("GetDiskFreeSpaceExW")
)

type menuEntry struct {
	id    int
	key   string // text key; "-" = separator
	ready bool
}

func buildMenu(h HWND) {
	menuBar, _, _ = pCreateMenu.Call()
	menuTitles = nil
	menuOwnerDrawn = curTheme != nil
	add := func(title string, items []menuEntry) {
		sub, _, _ := pCreatePopupMenu.Call()
		for _, it := range items {
			if it.key == "-" {
				pAppendMenuW.Call(sub, mfSeparator, 0, 0)
				continue
			}
			text := tr(it.key)
			flags := uintptr(mfString)
			if !it.ready {
				flags |= mfGrayed
				text += " " + tr("menu.coming")
			}
			pAppendMenuW.Call(sub, flags, uintptr(it.id), uintptr(unsafe.Pointer(u16(text))))
		}
		addTopMenu(sub, tr(title))
	}
	add("mb.file", []menuEntry{
		{cmdOpen, "m.open", true}, {cmdView, "m.view", true}, {cmdEdit, "m.edit", true}, {0, "-", false},
		{cmdRename, "m.rename", true}, {cmdMultiRename, "m.multirename", false}, {0, "-", false},
		{cmdCopy, "m.copy", true}, {cmdMove, "m.move", true}, {cmdNewFolder, "m.newfolder", true},
		{cmdDelete, "m.delete", true}, {cmdPurge, "m.purge", true}, {0, "-", false},
		{cmdProps, "m.props", true}, {cmdHash, "m.hash", true}, {0, "-", false}, {cmdExit, "m.exit", true},
	})
	add("mb.edit", []menuEntry{
		{cmdSelAll, "m.selall", true}, {cmdSelNone, "m.selnone", true}, {cmdSelInvert, "m.selinvert", true}, {0, "-", false},
		{cmdCut, "m.cut", true}, {cmdCopyClip, "m.copyclip", true}, {cmdPaste, "m.paste", true},
	})
	add("mb.view", []menuEntry{
		{cmdSortName, "m.sortname", true}, {cmdSortExt, "m.sortext", true}, {cmdSortSize, "m.sortsize", true},
		{cmdSortDate, "m.sortdate", true}, {cmdSortDesc, "m.sortdesc", true}, {0, "-", false},
		{cmdHidden, "m.hidden", true}, {cmdToolbarShow, "m.toolbarshow", true}, {cmdClLamp, "m.cllamp", true}, {cmdFilter, "m.filter", true}, {cmdRefresh, "m.refresh", true},
	})
	add("mb.nav", []menuEntry{
		{cmdBack, "m.back", true}, {cmdForward, "m.forward", true}, {cmdParent, "m.parent", true},
		{cmdRoot, "m.root", true}, {cmdDrive, "m.drive", true}, {0, "-", false}, {cmdBookmarks, "m.bookmarks", true},
	})
	add("mb.tabs", []menuEntry{
		{cmdNewTab, "m.newtab", true}, {cmdDupTab, "m.duptab", true}, {cmdCloseTab, "m.closetab", true},
		{cmdNextTab, "m.nexttab", true}, {cmdPrevTab, "m.prevtab", true}, {0, "-", false},
		{cmdLockTab, "m.locktab", false}, {cmdRenameTab, "m.renametab", false},
	})
	add("mb.tools", []menuEntry{
		{cmdSearch, "m.search", true}, {cmdCompare, "m.compare", true}, {cmdSync, "m.sync", false},
		{cmdArchive, "m.archive", false}, {0, "-", false}, {cmdHash, "m.hash", true}, {cmdVerify, "m.verify", true},
		{0, "-", false}, {cmdTerminal, "m.terminal", true},
	})
	add("mb.net", []menuEntry{{cmdSSH, "m.ssh", true}, {cmdProxy, "m.proxy", true}, {0, "-", false}, {cmdNetwork, "m.network", false}})
	add("mb.config", []menuEntry{{cmdToolbar, "m.toolbar", false}, {cmdKeys, "m.keys", false}})
	if cfgMenu, _, _ := pGetSubMenu.Call(menuBar, 7); cfgMenu != 0 {
		pInsertMenuW.Call(cfgMenu, 0, 0x400|0x10, themeMenu(), uintptr(unsafe.Pointer(u16(tr("m.appearance")))))
		pInsertMenuW.Call(cfgMenu, 1, 0x400|0x10, langMenu(), uintptr(unsafe.Pointer(u16(tr("m.language")))))
		pInsertMenuW.Call(cfgMenu, 2, 0x400|0x800, 0, 0) // MF_BYPOSITION | MF_SEPARATOR
	}
	add("mb.help", []menuEntry{{cmdDocs, "m.docs", true}, {cmdAbout, "m.about", true}})
	pSetMenu.Call(h, menuBar)
	updateMenuChecks()
}

func updateMenuChecks() {
	if menuBar == 0 {
		return
	}
	check := func(id int, on bool) {
		f := uintptr(0) // MF_BYCOMMAND | MF_UNCHECKED
		if on {
			f = 0x8 // MF_CHECKED
		}
		pCheckMenuItem.Call(menuBar, uintptr(id), f)
	}
	for i, id := range []int{cmdSortName, cmdSortExt, cmdSortSize, cmdSortDate} {
		check(id, cfg.SortKey == i)
	}
	check(cmdSortDesc, cfg.SortDesc)
	check(cmdHidden, !cfg.HideHidden)
	check(cmdClLamp, !cfg.HideCluckify)
	check(cmdToolbarShow, !cfg.HideToolbar)
	themeMenuChecks(check)
	pDrawMenuBar.Call(mainWnd)
}

// ---- function-key bar ----

var fkeys = []struct {
	id  int
	key string
}{
	{cmdView, "fk.f3"}, {cmdEdit, "fk.f4"}, {cmdCopy, "fk.f5"}, {cmdMove, "fk.f6"},
	{cmdNewFolder, "fk.f7"}, {cmdDelete, "fk.f8"}, {cmdTerminal, "fk.f9"}, {cmdExit, "fk.f10"},
}

func createFKeyBar(h HWND) {
	for _, f := range fkeys {
		b := child(h, "BUTTON", 0, 0, f.id)
		setText(b, tr(f.key))
		fkeyBtns = append(fkeyBtns, b)
	}
}

func layoutFKeyBar(x, y, w, hgt int) {
	n := len(fkeyBtns)
	if n == 0 {
		return
	}
	bw := w / n
	for i, b := range fkeyBtns {
		move(b, x+i*bw, y, bw-scale(2), hgt)
	}
}

// ---- commands ----

func runCommand(id int) {
	p := panes[active]
	if p == nil {
		return
	}
	defer func() {
		if id != cmdExit {
			focusActive()
		}
	}()
	if job.running && id != cmdAbout && id != cmdDocs {
		setText(statusLbl, tr("copy.busy"))
		return
	}
	if p.search != nil {
		switch id {
		case cmdRename, cmdCopy, cmdMove, cmdNewFolder, cmdDelete, cmdPurge, cmdCut, cmdCopyClip, cmdPaste, cmdEdit:
			setText(statusLbl, tr("search.noops"))
			return
		}
	}
	switch id {
	case cmdOpen:
		open(p)
	case cmdView:
		viewItem(p)
	case cmdEdit:
		editItem(p)
	case cmdRename:
		renameItem(p)
	case cmdCopy:
		copyItems(p)
	case cmdMove:
		moveItems(p)
	case cmdNewFolder:
		newFolder(p)
	case cmdDelete:
		deleteItems(p)
	case cmdPurge:
		purgeItems(p)
	case cmdProps:
		properties(p)
	case cmdHash, cmdVerify:
		hashItems(p)
	case cmdExit:
		pPostMessageW.Call(mainWnd, wmClose, 0, 0)
	case cmdSelAll:
		selectAll(p, true)
	case cmdSelNone:
		selectAll(p, false)
	case cmdSelInvert:
		invertSelection(p)
	case cmdCut:
		clipPut(p, true)
	case cmdCopyClip:
		clipPut(p, false)
	case cmdPaste:
		clipPaste(p)
	case cmdSortName, cmdSortExt, cmdSortSize, cmdSortDate:
		setSort(id-cmdSortName, cfg.SortDesc)
	case cmdSortDesc:
		setSort(cfg.SortKey, !cfg.SortDesc)
	case cmdHidden:
		cfg.HideHidden = !cfg.HideHidden
		updateMenuChecks()
		saveState()
		for _, q := range panes {
			applyFilter(q)
		}
	case cmdFilter:
		showFilter(p)
	case cmdClLamp:
		cfg.HideCluckify = !cfg.HideCluckify
		updateMenuChecks()
		saveState()
		if cfg.HideCluckify {
			showLamp(clLast)
		} else {
			go func() {
				select {
				case clResult <- queryCluckify():
				default:
				}
			}()
		}
	case cmdProxy:
		startViaProxy(p)
	case cmdToolbarShow:
		cfg.HideToolbar = !cfg.HideToolbar
		showToolbar()
		saveState()
		updateMenuChecks()
		relayout()
	case cmdCompare:
		compareFolders()
	case cmdSSH:
		sshMenu(p)
	case cmdRefresh:
		refresh(p)
	case cmdBack:
		historyGo(p, false)
	case cmdForward:
		historyGo(p, true)
	case cmdParent:
		goUp(p)
	case cmdRoot:
		if p.path != "" {
			navigate(p, filepath.VolumeName(p.path)+`\`, "")
		}
	case cmdDrive:
		driveMenu(p)
	case cmdBookmarks:
		bookmarkMenu(p)
	case cmdNewTab, cmdDupTab:
		newTab(p)
	case cmdCloseTab:
		closeTab(p)
	case cmdNextTab:
		cycleTab(p, 1)
	case cmdPrevTab:
		cycleTab(p, -1)
	case cmdSearch:
		searchItems(p)
	case cmdTerminal:
		terminal(p)
	case cmdDocs:
		shellOpen(mainWnd, "https://github.com/caffinatedchicken/CluckingFiles#readme")
	case cmdAbout:
		msgBox(mainWnd, fmt.Sprintf(tr("about"), version.Version, settingsWhere()), tr("m.about"), mbOK|mbIconInformation)
	}
}

func settingsWhere() string {
	if cfgDir == "" {
		return "-"
	}
	return cfgDir
}

func setSort(key int, desc bool) {
	cfg.SortKey, cfg.SortDesc = key, desc
	updateMenuChecks()
	saveState()
	for _, q := range panes {
		if q.search == nil {
			listing.SortBy(q.all, listing.SortKey(key), desc)
		} else if len(q.all) > 1 {
			listing.SortBy(q.all[1:], listing.SortKey(key), desc)
		}
		applyFilter(q)
	}
}

// sortColumn: a click on a column header sorts by it; a second click reverses.
func sortColumn(col int) {
	key := []int{0, 2, 3, 1}[col] // name, size, date, attr→ext
	if key == cfg.SortKey {
		setSort(key, !cfg.SortDesc)
	} else {
		setSort(key, false)
	}
}

func setSel(list HWND, i int, on bool) {
	it := LVITEMW{StateMask: lvisSelected}
	if on {
		it.State = lvisSelected
	}
	send(list, lvmSetItemState, uintptr(i), uintptr(unsafe.Pointer(&it)))
}

func selectAll(p *pane, on bool) {
	setSel(p.list, -1, on) // -1 = every item
	if on && len(p.entries) > 0 && p.entries[0].Kind == listing.Up {
		setSel(p.list, 0, false)
	}
	updateStatus()
}

func invertSelection(p *pane) {
	for i := range p.entries {
		if p.entries[i].Kind == listing.Up {
			continue
		}
		st := send(p.list, 0x102C, uintptr(i), lvisSelected) // LVM_GETITEMSTATE
		setSel(p.list, i, st&lvisSelected == 0)
	}
	updateStatus()
}

func focusedEntry(p *pane) (listing.Entry, string, bool) {
	i := focused(p.list)
	if i < 0 || i >= len(p.entries) || p.path == "" {
		return listing.Entry{}, "", false
	}
	e := p.entries[i]
	return e, filepath.Join(p.path, e.Name), e.Kind != listing.Up && e.Kind != listing.Drive
}

// F3: show a file with its normal viewer – never runs a program.
func viewItem(p *pane) {
	e, full, ok := focusedEntry(p)
	if !ok {
		return
	}
	if e.IsContainer() {
		open(p)
		return
	}
	if listing.IsProgram(e.Name) {
		setText(statusLbl, tr("view.program"))
		return
	}
	if err := shellOpen(mainWnd, full); err != nil {
		msgBox(mainWnd, errText("err.open", full, err), "CluckingFiles", mbOK|mbIconError)
	}
}

// F4: open in Notepad – the file is only read as text, never executed.
func editItem(p *pane) {
	e, full, ok := focusedEntry(p)
	if !ok || e.IsContainer() {
		return
	}
	r, _, _ := pShellExecuteW.Call(mainWnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16("notepad.exe"))),
		uintptr(unsafe.Pointer(u16(`"`+full+`"`))), 0, 1)
	if r <= 32 {
		msgBox(mainWnd, errText("err.open", full, syscall.Errno(r)), "CluckingFiles", mbOK|mbIconError)
	}
}

// F9: a terminal in the pane's folder (Windows Terminal if installed, else cmd).
func terminal(p *pane) {
	dir := p.path
	if dir == "" {
		dir = `C:\`
	}
	exe, args := "cmd.exe", ""
	if wt, err := exec.LookPath("wt.exe"); err == nil {
		exe, args = wt, `-d "`+dir+`"`
	}
	r, _, _ := pShellExecuteW.Call(mainWnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(exe))),
		uintptr(unsafe.Pointer(u16(args))), uintptr(unsafe.Pointer(u16(dir))), 1)
	if r <= 32 {
		msgBox(mainWnd, errText("err.open", exe, syscall.Errno(r)), "CluckingFiles", mbOK|mbIconError)
	}
}

type shellExecuteInfo struct {
	Size                    uint32
	Mask                    uint32
	Hwnd                    uintptr
	Verb, File, Params, Dir *uint16
	Show                    int32
	InstApp, IDList         uintptr
	Class                   *uint16
	KeyClass                uintptr
	HotKey                  uint32
	IconOrMonitor, Process  uintptr
}

// Alt+Enter: Windows' own Properties window.
func properties(p *pane) {
	_, full, ok := focusedEntry(p)
	if !ok {
		if p.path == "" {
			return
		}
		full = p.path
	}
	if p.search != nil {
		if e, _, ok2 := focusedEntry(p); ok2 {
			full = filepath.Join(p.search.root, e.Name)
		}
	}
	sei := shellExecuteInfo{Mask: 0xC, Hwnd: mainWnd, Verb: u16("properties"), File: u16(full), Show: 1} // SEE_MASK_INVOKEIDLIST
	sei.Size = uint32(unsafe.Sizeof(sei))
	if r, _, e := pShellExecuteExW.Call(uintptr(unsafe.Pointer(&sei))); r == 0 {
		msgBox(mainWnd, errText("err.open", full, e), "CluckingFiles", mbOK|mbIconError)
	}
}

// Alt+F1 / Alt+F2: choose a drive for the left / right pane.
func driveMenu(p *pane) {
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	ds := listing.Drives()
	cur := settings.DriveKey(p.path)
	for i, d := range ds {
		label := "&" + d.Name
		if last := p.driveLast[settings.DriveKey(d.Name)]; last != "" && !strings.EqualFold(last, d.Name) {
			label += "\t" + last
		}
		flags := uintptr(mfString)
		if cur != "" && settings.DriveKey(d.Name) == cur {
			flags |= 0x8 // MF_CHECKED: the drive you are on
		}
		pAppendMenuW.Call(menu, flags, uintptr(100+i), uintptr(unsafe.Pointer(u16(label))))
	}
	var r [4]int32
	pGetWindowRect.Call(p.list, uintptr(unsafe.Pointer(&r)))
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightButton, uintptr(r[0]+int32(scale(10))), uintptr(r[1]), 0, mainWnd, 0)
	if cmd >= 100 && int(cmd-100) < len(ds) {
		root := ds[cmd-100].Name
		k := settings.DriveKey(root)
		target := root
		// Another drive: back to where you were on it. The drive you are
		// already on: to its root (as in classic commanders).
		if last := p.driveLast[k]; last != "" && k != cur {
			if st, err := os.Stat(last); err == nil && st.IsDir() {
				target = last
			}
		}
		navigate(p, target, "")
	}
}

// freeSpace returns "free of total" for the drive holding path, or "".
func freeSpace(path string) string {
	if path == "" {
		return ""
	}
	root := filepath.VolumeName(path) + `\`
	var free, total, totalFree uint64
	r, _, _ := pGetDiskFreeSpaceExW.Call(uintptr(unsafe.Pointer(u16(root))), uintptr(unsafe.Pointer(&free)),
		uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&totalFree)))
	if r == 0 {
		return ""
	}
	return fmt.Sprintf(tr("free"), listing.FormatSize(int64(free)), listing.FormatSize(int64(total)))
}
