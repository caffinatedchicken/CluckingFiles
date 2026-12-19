package main

import (
	"syscall"
	"unsafe"
)

// A small modal "type a name" box built from plain Win32 controls (no
// dialog resources). Enter = OK, Esc = Cancel, Tab moves between controls.

var (
	pIsDialogMessageW   = user32.NewProc("IsDialogMessageW")
	pEnableWindow       = user32.NewProc("EnableWindow")
	pDestroyWindow      = user32.NewProc("DestroyWindow")
	pGetWindowTextW     = user32.NewProc("GetWindowTextW")
	pGetWindowTextLenW  = user32.NewProc("GetWindowTextLengthW")
	pGetWindowRect      = user32.NewProc("GetWindowRect")
	pSetForegroundWnd   = user32.NewProc("SetForegroundWindow")
	pAdjustWindowRectEx = user32.NewProc("AdjustWindowRectEx")
	inputClassDone      bool
	inputState          struct {
		edit   HWND
		done   bool
		ok     bool
		result string
	}
)

const (
	wmCommand  = 0x0111
	wmClose    = 0x0010
	esAutoHScr = 0x0080
	bsDefPush  = 0x0001
	emSetSel   = 0x00B1
	idOK       = 1
	idCancel   = 2
	wsCaption  = 0x00C00000
	wsSysMenu  = 0x00080000
	wsPopup    = 0x80000000
	wsExDlgMod = 0x00000001
)

func inputProc(h HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case wmCommand:
		switch wp & 0xFFFF {
		case idOK:
			n, _, _ := pGetWindowTextLenW.Call(inputState.edit)
			buf := make([]uint16, n+1)
			pGetWindowTextW.Call(inputState.edit, uintptr(unsafe.Pointer(&buf[0])), n+1)
			inputState.result = syscall.UTF16ToString(buf)
			inputState.ok, inputState.done = true, true
			return 0
		case idCancel:
			inputState.done = true
			return 0
		}
	case wmClose:
		inputState.done = true
		return 0
	}
	r, _, _ := pDefWindowProcW.Call(h, uintptr(msg), wp, lp)
	return r
}

// askName shows the box and returns the typed text. selEnd > 0 preselects
// only the first selEnd characters (the name without its extension).
func askName(owner HWND, title, prompt, initial string, selEnd int) (string, bool) {
	inst, _, _ := pGetModuleHandleW.Call(0)
	cls := u16("CluckingFilesInput")
	if !inputClassDone {
		cursor, _, _ := pLoadCursorW.Call(0, 32512)
		wc := WNDCLASSEXW{WndProc: syscall.NewCallback(inputProc), Instance: inst, Cursor: cursor, Background: 16, ClassName: cls}
		wc.Size = uint32(unsafe.Sizeof(wc))
		pRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		inputClassDone = true
	}
	cw, ch := scale(440), scale(130)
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
		return "", false
	}
	m := scale(12)
	lbl := child(dlg, "STATIC", ssNoPrefix, 0, 10)
	setText(lbl, prompt)
	move(lbl, m, m, cw-2*m, scale(20))
	edit := child(dlg, "EDIT", wsTabStop|esAutoHScr, wsExClientEdge, 11)
	move(edit, m, m+scale(24), cw-2*m, scale(26))
	setText(edit, initial)
	bw, bh := scale(90), scale(28)
	ok := child(dlg, "BUTTON", wsTabStop|bsDefPush, 0, idOK)
	setText(ok, tr("ok"))
	move(ok, cw-m-2*bw-scale(8), ch-m-bh, bw, bh)
	cancel := child(dlg, "BUTTON", wsTabStop, 0, idCancel)
	setText(cancel, tr("cancel"))
	move(cancel, cw-m-bw, ch-m-bh, bw, bh)

	inputState.edit, inputState.done, inputState.ok, inputState.result = edit, false, false, ""
	pEnableWindow.Call(owner, 0)
	pShowWindow.Call(dlg, 5) // SW_SHOW
	pSetForegroundWnd.Call(dlg)
	pSetFocus.Call(edit)
	end := uintptr(selEnd)
	if selEnd <= 0 {
		end = ^uintptr(0) // all
	}
	send(edit, emSetSel, 0, end)

	var msg MSG
	for !inputState.done {
		r, _, _ := pGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			inputState.done = true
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
	return inputState.result, inputState.ok
}
