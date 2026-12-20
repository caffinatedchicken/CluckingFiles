package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
)

// Files on the real Windows clipboard (CF_HDROP), so Ctrl+C/X/V work between
// CluckingFiles and Explorer in both directions. Pasting always goes through
// our own engine and question box – never through the shell.

var (
	pOpenClipboard    = user32.NewProc("OpenClipboard")
	pCloseClipboard   = user32.NewProc("CloseClipboard")
	pEmptyClipboard   = user32.NewProc("EmptyClipboard")
	pSetClipboardData = user32.NewProc("SetClipboardData")
	pGetClipboardData = user32.NewProc("GetClipboardData")
	pIsClipFmtAvail   = user32.NewProc("IsClipboardFormatAvailable")
	pRegisterClipFmt  = user32.NewProc("RegisterClipboardFormatW")
	pGlobalAlloc      = kernel32.NewProc("GlobalAlloc")
	pGlobalLock       = kernel32.NewProc("GlobalLock")
	pGlobalUnlock     = kernel32.NewProc("GlobalUnlock")
	pGlobalFree       = kernel32.NewProc("GlobalFree")
	pDragQueryFileW   = syscall.NewLazyDLL("shell32.dll").NewProc("DragQueryFileW")
	cfPreferredEffect uintptr
)

const (
	cfHDrop      = 15
	gmemMoveable = 0x0002
	effectCopy   = 1
	effectMove   = 2
)

func effectFormat() uintptr {
	if cfPreferredEffect == 0 {
		cfPreferredEffect, _, _ = pRegisterClipFmt.Call(uintptr(unsafe.Pointer(u16("Preferred DropEffect"))))
	}
	return cfPreferredEffect
}

func openClip() bool {
	for i := 0; i < 5; i++ { // another program may hold it for a moment
		if r, _, _ := pOpenClipboard.Call(mainWnd); r != 0 {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

func globalBytes(b []byte) uintptr {
	h, _, _ := pGlobalAlloc.Call(gmemMoveable, uintptr(len(b)))
	if h == 0 {
		return 0
	}
	p, _, _ := pGlobalLock.Call(h)
	if p == 0 {
		pGlobalFree.Call(h)
		return 0
	}
	copy(unsafe.Slice((*byte)(unsafe.Pointer(p)), len(b)), b)
	pGlobalUnlock.Call(h)
	return h
}

// clipPut puts the selected items on the clipboard; cut = Ctrl+X.
func clipPut(p *pane, cut bool) {
	if p.path == "" {
		return
	}
	names := selectedNames(p)
	if len(names) == 0 {
		return
	}
	// DROPFILES header (20 bytes): pFiles=20, pt={0,0}, fNC=0, fWide=1
	buf := []byte{20, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0}
	for _, n := range names {
		u, _ := syscall.UTF16FromString(filepath.Join(p.path, n))
		for _, c := range u {
			buf = append(buf, byte(c), byte(c>>8))
		}
	}
	buf = append(buf, 0, 0)
	effect := uint32(effectCopy)
	if cut {
		effect = effectMove
	}
	if !openClip() {
		setText(statusLbl, tr("clip.busy"))
		return
	}
	defer pCloseClipboard.Call()
	pEmptyClipboard.Call()
	if h := globalBytes(buf); h == 0 || func() bool { r, _, _ := pSetClipboardData.Call(cfHDrop, h); return r == 0 }() {
		setText(statusLbl, tr("clip.busy"))
		return
	}
	if h := globalBytes([]byte{byte(effect), byte(effect >> 8), byte(effect >> 16), byte(effect >> 24)}); h != 0 {
		pSetClipboardData.Call(effectFormat(), h)
	}
	key := "clip.copied"
	if cut {
		key = "clip.cut"
	}
	setText(statusLbl, fmt.Sprintf(tr(key), len(names)))
}

func clipHasFiles() bool {
	r, _, _ := pIsClipFmtAvail.Call(cfHDrop)
	return r != 0
}

// clipPaste copies (or, after a cut, moves) the clipboard files into p's folder.
func clipPaste(p *pane) {
	if p.path == "" || job.running {
		return
	}
	if !clipHasFiles() {
		setText(statusLbl, tr("clip.empty"))
		return
	}
	if !openClip() {
		setText(statusLbl, tr("clip.busy"))
		return
	}
	var paths []string
	h, _, _ := pGetClipboardData.Call(cfHDrop)
	if h != 0 {
		n, _, _ := pDragQueryFileW.Call(h, 0xFFFFFFFF, 0, 0)
		for i := uintptr(0); i < n; i++ {
			l, _, _ := pDragQueryFileW.Call(h, i, 0, 0)
			b := make([]uint16, l+1)
			pDragQueryFileW.Call(h, i, uintptr(unsafe.Pointer(&b[0])), l+1)
			paths = append(paths, syscall.UTF16ToString(b))
		}
	}
	move := false
	if e, _, _ := pGetClipboardData.Call(effectFormat()); e != 0 {
		if ptr, _, _ := pGlobalLock.Call(e); ptr != 0 {
			move = *(*uint32)(unsafe.Pointer(ptr))&effectMove != 0
			pGlobalUnlock.Call(e)
		}
	}
	pCloseClipboard.Call()
	if len(paths) == 0 {
		setText(statusLbl, tr("clip.empty"))
		return
	}
	srcDir := filepath.Dir(paths[0])
	var names []string
	for _, x := range paths {
		if !strings.EqualFold(filepath.Dir(x), srcDir) {
			msgBox(mainWnd, tr("clip.mixed"), tr("menu.pastetitle"), mbOK|mbIconWarning)
			return
		}
		names = append(names, filepath.Base(x))
	}
	if move && strings.EqualFold(strings.TrimRight(srcDir, `\`), strings.TrimRight(p.path, `\`)) {
		setText(statusLbl, fmt.Sprintf(tr("clip.samefolder"), listing.Visible(p.path)))
		return
	}
	runTransfer(srcDir, names, p, move)
	if move && !job.running {
		return
	}
	if move { // a cut is used once, like in Explorer
		if openClip() {
			pEmptyClipboard.Call()
			pCloseClipboard.Call()
		}
	}
}
