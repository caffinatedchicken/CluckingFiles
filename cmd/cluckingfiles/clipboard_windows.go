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

func openClip() bool { return openClipFor(mainWnd) }

func openClipFor(owner uintptr) bool {
	for i := 0; i < 5; i++ { // another program may hold it for a moment
		if r, _, _ := pOpenClipboard.Call(owner); r != 0 {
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

// clipWrite puts full paths on the clipboard as CF_HDROP (+ Preferred
// DropEffect). owner must be a window of this process.
func clipWrite(owner uintptr, paths []string, cut bool) error {
	// DROPFILES header (20 bytes): pFiles=20, pt={0,0}, fNC=0, fWide=1
	buf := []byte{20, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 0, 0}
	for _, x := range paths {
		u, err := syscall.UTF16FromString(x)
		if err != nil {
			return err
		}
		for _, c := range u {
			buf = append(buf, byte(c), byte(c>>8))
		}
	}
	buf = append(buf, 0, 0)
	effect := uint32(effectCopy)
	if cut {
		effect = effectMove
	}
	if !openClipFor(owner) {
		return fmt.Errorf("OpenClipboard failed")
	}
	defer pCloseClipboard.Call()
	if r, _, e := pEmptyClipboard.Call(); r == 0 {
		return fmt.Errorf("EmptyClipboard: %v", e)
	}
	h := globalBytes(buf)
	if h == 0 {
		return fmt.Errorf("GlobalAlloc failed")
	}
	if r, _, e := pSetClipboardData.Call(cfHDrop, h); r == 0 {
		pGlobalFree.Call(h)
		return fmt.Errorf("SetClipboardData(CF_HDROP): %v", e)
	}
	if h := globalBytes([]byte{byte(effect), byte(effect >> 8), byte(effect >> 16), byte(effect >> 24)}); h != 0 {
		if r, _, _ := pSetClipboardData.Call(effectFormat(), h); r == 0 {
			pGlobalFree.Call(h)
		}
	}
	return nil
}

// clipRead returns the files on the clipboard and whether they were cut.
func clipRead(owner uintptr) (paths []string, move bool, err error) {
	if !openClipFor(owner) {
		return nil, false, fmt.Errorf("OpenClipboard failed")
	}
	defer pCloseClipboard.Call()
	h, _, e := pGetClipboardData.Call(cfHDrop)
	if h == 0 {
		return nil, false, fmt.Errorf("GetClipboardData(CF_HDROP): %v", e)
	}
	n, _, _ := pDragQueryFileW.Call(h, 0xFFFFFFFF, 0, 0)
	for i := uintptr(0); i < n; i++ {
		l, _, _ := pDragQueryFileW.Call(h, i, 0, 0)
		b := make([]uint16, l+1)
		pDragQueryFileW.Call(h, i, uintptr(unsafe.Pointer(&b[0])), l+1)
		paths = append(paths, syscall.UTF16ToString(b))
	}
	if eh, _, _ := pGetClipboardData.Call(effectFormat()); eh != 0 {
		if ptr, _, _ := pGlobalLock.Call(eh); ptr != 0 {
			move = *(*uint32)(unsafe.Pointer(ptr))&effectMove != 0
			pGlobalUnlock.Call(eh)
		}
	}
	return paths, move, nil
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
	var paths []string
	for _, n := range names {
		paths = append(paths, filepath.Join(p.path, n))
	}
	if err := clipWrite(mainWnd, paths, cut); err != nil {
		setText(statusLbl, tr("clip.busy")+" ("+err.Error()+")")
		return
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
	paths, move, err := clipRead(mainWnd)
	if err != nil {
		setText(statusLbl, tr("clip.empty")+" ("+err.Error()+")")
		return
	}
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
