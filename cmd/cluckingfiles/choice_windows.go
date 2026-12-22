package main

import (
	"strings"
	"syscall"
	"unsafe"
)

// askChoice shows a question with buttons that say what they do ("Skip",
// "Keep both", "Cancel") instead of Yes/No that need a legend. Returns the
// index of the pressed button; the last button is the safe "cancel" and is
// also what Esc and the close box give. Enter presses the first button.

var (
	choiceClassDone bool
	choiceState     struct {
		done   bool
		result int
		n      int
		cancel int
	}
)

const ssLeft = 0x0000

func choiceProc(h HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmCommand:
		id := int(wp & 0xFFFF)
		switch {
		case id == idOK: // Enter
			choiceState.result, choiceState.done = 0, true
		case id == idCancel: // Esc
			choiceState.result, choiceState.done = choiceState.cancel, true
		case id >= 100 && id < 100+choiceState.n:
			choiceState.result, choiceState.done = id-100, true
		}
		return 0
	case wmClose:
		choiceState.result, choiceState.done = choiceState.cancel, true
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, uintptr(msg), wp, lp)
	return r
}

func askChoice(owner HWND, title, text string, buttons []string) int {
	return askChoiceSafe(owner, title, text, buttons, len(buttons)-1)
}

// askChoiceSafe: Esc and the close box give the button at index cancel. For a
// dangerous question put the safe button first and pass cancel 0, so Enter,
// Esc and the close box all choose it.
func askChoiceSafe(owner HWND, title, text string, buttons []string, cancel int) int {
	return askChoiceW(owner, title, text, buttons, cancel, 500)
}

// askChoiceW is askChoiceSafe with a minimum box width (unscaled pixels), for
// long unbreakable lines such as checksums.
func askChoiceW(owner HWND, title, text string, buttons []string, cancel, minWidth int) int {
	inst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("CluckingFilesChoice")
	if !choiceClassDone {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		wc := WNDCLASSEXW{WndProc: syscall.NewCallback(choiceProc), Instance: inst, Cursor: cursor, Background: 16, ClassName: cls}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		choiceClassDone = true
	}
	m := scale(14)
	bws := make([]int, len(buttons))
	total := 0
	for i, b := range buttons {
		bws[i] = scale(28) + len([]rune(b))*scale(8)
		if bws[i] < scale(90) {
			bws[i] = scale(90)
		}
		total += bws[i] + scale(8)
	}
	cw := scale(minWidth)
	if total-scale(8)+2*m > cw { // the buttons decide the width when they need more room
		cw = total - scale(8) + 2*m
	}
	perLine := 62 * cw / scale(500)
	lines := 0
	for _, l := range strings.Split(text, "\n") {
		lines += 1 + len([]rune(l))/perLine
	}
	th := lines * scale(19)
	bh := scale(30)
	ch := m + th + m + bh + m
	r := [4]int32{0, 0, int32(cw), int32(ch)}
	style := uintptr(wsPopup | wsCaption | wsSysMenu)
	pAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&r)), style, 0, wsExDlgMod)
	w, hh := int(r[2]-r[0]), int(r[3]-r[1])
	var or [4]int32
	pGetWindowRect.Call(owner, uintptr(unsafe.Pointer(&or)))
	x, y := int(or[0])+(int(or[2]-or[0])-w)/2, int(or[1])+(int(or[3]-or[1])-hh)/3
	dlg, _, _ := pCreateWindowExW.Call(wsExDlgMod, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(u16(title))),
		style, uintptr(x), uintptr(y), uintptr(w), uintptr(hh), owner, 0, inst, 0)
	if dlg == 0 {
		return cancel
	}
	lbl := child(dlg, "STATIC", ssNoPrefix|ssLeft, 0, 10)
	setText(lbl, strings.ReplaceAll(text, "\n", "\r\n"))
	move(lbl, m, m, cw-2*m, th)
	// buttons right-aligned, first (default) leftmost
	bx := cw - m - total + scale(8)
	var first HWND
	for i, b := range buttons {
		style := uintptr(wsTabStop)
		if i == 0 {
			style |= bsDefPush
		}
		btn := child(dlg, "BUTTON", style, 0, 100+i)
		setText(btn, b)
		move(btn, bx, ch-m-bh, bws[i], bh)
		bx += bws[i] + scale(8)
		if i == 0 {
			first = btn
		}
	}
	choiceState.done, choiceState.result, choiceState.n, choiceState.cancel = false, cancel, len(buttons), cancel
	pEnableWindow.Call(owner, 0)
	pShowWindow.Call(dlg, 5)
	pSetForegroundWnd.Call(dlg)
	pSetFocus.Call(first)
	var msg MSG
	for !choiceState.done {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if d, _, _ := pIsDialogMessageW.Call(dlg, uintptr(unsafe.Pointer(&msg))); d != 0 {
			continue
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		pDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	pEnableWindow.Call(owner, 1)
	pDestroyWindow.Call(dlg)
	pSetForegroundWnd.Call(owner)
	return choiceState.result
}
