package main

import (
	"fmt"
	"os"
	"strings"
	"time"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
	"github.com/caffinatedchicken/CluckingFiles/internal/settings"
)

// ---- M2: tabs, history and bookmarks ----

type tabState struct {
	path, sel string
	hist      settings.History
}

var (
	cfg          settings.Settings
	cfgDir       string
	navNoHistory bool // set while switching tabs or walking history
)

const (
	tcmFirst      = 0x1300
	tcmGetCurSel  = tcmFirst + 11
	tcmSetCurSel  = tcmFirst + 12
	tcmDeleteItem = tcmFirst + 8
	tcmInsertItem = tcmFirst + 62 // TCM_INSERTITEMW
	tcmSetItem    = tcmFirst + 61 // TCM_SETITEMW
	tcifText      = 0x0001
	tcsFocusNever = 0x8000
	tcnSelChange  = uint32(0xFFFFFDD9) // TCN_SELCHANGE = -551
	vkMenu        = 0x12
	vkLeft        = 0x25
	vkRight       = 0x27
	vkD           = 0x44
	vkT           = 0x54
	vkW           = 0x57
)

type tcItem struct {
	Mask, State, StateMask uint32
	Text                   *uint16
	TextMax                int32
	Image                  int32
	Param                  uintptr
}

func tabLabel(path string) string {
	if path == "" {
		return tr("drives")
	}
	n := listing.BaseName(path)
	if n == "" {
		n = strings.TrimRight(path, `\`) + `\`
	}
	r := []rune(listing.Visible(n))
	if len(r) > 22 {
		n = string(r[:21]) + "…"
	} else {
		n = string(r)
	}
	return n
}

func tabInsert(p *pane, idx int, label string) {
	it := tcItem{Mask: tcifText, Text: u16(label)}
	send(p.tabCtl, tcmInsertItem, uintptr(idx), uintptr(unsafe.Pointer(&it)))
}

func tabSetLabel(p *pane, idx int, label string) {
	it := tcItem{Mask: tcifText, Text: u16(label)}
	send(p.tabCtl, tcmSetItem, uintptr(idx), uintptr(unsafe.Pointer(&it)))
}

// afterNav is called by navigate when a pane shows a folder: it records
// history and keeps the tab's path and label up to date.
func afterNav(p *pane, old string) {
	if p.path != "" && p.search == nil {
		if k := settings.DriveKey(p.path); k != "" {
			if p.driveLast == nil {
				p.driveLast = map[string]string{}
			}
			p.driveLast[k] = p.path
		}
	}
	if len(p.tabs) == 0 {
		return
	}
	t := p.tabs[p.cur]
	if !navNoHistory && p.ready && !strings.EqualFold(old, p.path) {
		t.hist.Visit(old)
	}
	t.path = p.path
	tabSetLabel(p, p.cur, tabLabel(p.path))
}

// existingOrParent walks up to the nearest folder that exists ("" = drives).
func existingOrParent(path string) string {
	for path != "" {
		if fi, err := os.Stat(path); err == nil && fi.IsDir() {
			return path
		}
		path = listing.Parent(path)
	}
	return ""
}

func rememberSel(p *pane) {
	if len(p.tabs) == 0 {
		return
	}
	if i := focused(p.list); i >= 0 && i < len(p.entries) {
		p.tabs[p.cur].sel = p.entries[i].Name
	}
}

func switchTab(p *pane, idx int) {
	if idx < 0 || idx >= len(p.tabs) {
		return
	}
	rememberSel(p)
	p.cur = idx
	send(p.tabCtl, tcmSetCurSel, uintptr(idx), 0)
	t := p.tabs[idx]
	path := existingOrParent(t.path)
	navNoHistory = true
	navigate(p, path, t.sel)
	navNoHistory = false
	if path != t.path {
		setText(statusLbl, fmt.Sprintf(tr("err.notfound"), t.path, nameOrDrives(path)))
	}
}

func newTab(p *pane) {
	rememberSel(p)
	t := &tabState{path: p.path, sel: p.tabs[p.cur].sel}
	idx := p.cur + 1
	p.tabs = append(p.tabs[:idx], append([]*tabState{t}, p.tabs[idx:]...)...)
	tabInsert(p, idx, tabLabel(t.path))
	switchTab(p, idx)
	saveState()
}

func closeTab(p *pane) {
	if len(p.tabs) <= 1 {
		setText(statusLbl, tr("tab.last"))
		return
	}
	idx := p.cur
	p.tabs = append(p.tabs[:idx], p.tabs[idx+1:]...)
	send(p.tabCtl, tcmDeleteItem, uintptr(idx), 0)
	if idx >= len(p.tabs) {
		idx = len(p.tabs) - 1
	}
	p.cur = -1
	switchTabNoSave(p, idx)
	saveState()
}

func switchTabNoSave(p *pane, idx int) {
	p.cur = idx
	send(p.tabCtl, tcmSetCurSel, uintptr(idx), 0)
	t := p.tabs[idx]
	navNoHistory = true
	navigate(p, existingOrParent(t.path), t.sel)
	navNoHistory = false
}

func cycleTab(p *pane, dir int) {
	if len(p.tabs) > 1 {
		switchTab(p, (p.cur+dir+len(p.tabs))%len(p.tabs))
	}
}

func historyGo(p *pane, forward bool) {
	if len(p.tabs) == 0 {
		return
	}
	t := p.tabs[p.cur]
	var dest string
	var ok bool
	if forward {
		dest, ok = t.hist.Forward(p.path)
	} else {
		dest, ok = t.hist.Back(p.path)
	}
	if !ok {
		return
	}
	path := existingOrParent(dest)
	navNoHistory = true
	navigate(p, path, "")
	navNoHistory = false
	if path != dest {
		setText(statusLbl, fmt.Sprintf(tr("err.notfound"), dest, nameOrDrives(path)))
	}
}

// ---- bookmarks (Ctrl+D) ----

func bookmarkMenu(p *pane) {
	defer focusActive()
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	sub, _, _ := pCreatePopupMenu.Call()
	for i, b := range cfg.Bookmarks {
		label := fmt.Sprintf("&%d  %s", (i+1)%10, listing.Visible(b))
		if i >= 10 {
			label = listing.Visible(b)
		}
		pAppendMenuW.Call(menu, mfString, uintptr(100+i), uintptr(unsafe.Pointer(u16(label))))
		pAppendMenuW.Call(sub, mfString, uintptr(500+i), uintptr(unsafe.Pointer(u16(listing.Visible(b)))))
	}
	if len(cfg.Bookmarks) == 0 {
		pAppendMenuW.Call(menu, mfString|mfGrayed, 0, uintptr(unsafe.Pointer(u16(tr("bm.none")))))
	}
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	already := false
	for _, b := range cfg.Bookmarks {
		if strings.EqualFold(b, p.path) {
			already = true
		}
	}
	flags := uintptr(mfString)
	if p.path == "" || already {
		flags |= mfGrayed
	}
	pAppendMenuW.Call(menu, flags, 1, uintptr(unsafe.Pointer(u16(fmt.Sprintf(tr("bm.add"), tabLabel(p.path))))))
	if len(cfg.Bookmarks) > 0 {
		pAppendMenuW.Call(menu, mfString|0x10, sub, uintptr(unsafe.Pointer(u16(tr("bm.remove"))))) // MF_POPUP
	} else {
		pDestroyMenu.Call(sub)
	}
	var r [4]int32
	pGetWindowRect.Call(p.list, uintptr(unsafe.Pointer(&r)))
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightButton, uintptr(r[0]+int32(scale(20))), uintptr(r[1]+int32(scale(20))), 0, mainWnd, 0)
	switch {
	case cmd == 1:
		cfg.AddBookmark(p.path)
		saveState()
		setText(statusLbl, fmt.Sprintf(tr("bm.added"), listing.Visible(p.path)))
	case cmd >= 100 && cmd < 100+uintptr(len(cfg.Bookmarks)):
		b := cfg.Bookmarks[cmd-100]
		path := existingOrParent(b)
		navigate(p, path, "")
		if path != b {
			setText(statusLbl, fmt.Sprintf(tr("err.notfound"), b, nameOrDrives(path)))
		}
	case cmd >= 500 && cmd < 500+uintptr(len(cfg.Bookmarks)):
		b := cfg.Bookmarks[cmd-500]
		cfg.RemoveBookmark(int(cmd - 500))
		saveState()
		setText(statusLbl, fmt.Sprintf(tr("bm.removed"), listing.Visible(b)))
	}
}

// ---- load and save ----

func loadState(defaults [2]string) {
	cfgDir = settings.Dir()
	var err error
	cfg, err = settings.Load(cfgDir)
	if err != nil {
		// keep the broken file for inspection, start fresh, and say so
		broken := cfgDir + `\` + settings.FileName
		os.Rename(broken, broken+".broken-"+time.Now().Format("20060102-150405"))
		setText(statusLbl, tr("cfg.broken"))
	}
	for i, p := range panes {
		ps := cfg.Panes[i]
		p.driveLast = map[string]string{}
		for k, v := range ps.DriveLast {
			p.driveLast[k] = v
		}
		if len(ps.Tabs) == 0 {
			ps = settings.Pane{Tabs: []settings.Tab{{Path: defaults[i]}}}
		}
		for j, t := range ps.Tabs {
			p.tabs = append(p.tabs, &tabState{path: t.Path, sel: t.Sel})
			tabInsert(p, j, tabLabel(t.Path))
		}
		switchTabNoSave(p, ps.Active)
		p.ready = true
	}
}

func saveState() {
	if cfgDir == "" {
		return
	}
	for i, p := range panes {
		rememberSel(p)
		var ps settings.Pane
		for _, t := range p.tabs {
			ps.Tabs = append(ps.Tabs, settings.Tab{Path: t.path, Sel: t.sel})
		}
		ps.Active = p.cur
		ps.DriveLast = p.driveLast
		cfg.Panes[i] = ps
	}
	if err := settings.Save(cfgDir, cfg); err != nil {
		setText(statusLbl, tr("cfg.savefail")+" ("+err.Error()+")")
	}
}
