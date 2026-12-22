package main

import (
	"syscall"
	"unsafe"
)

// Minimal Win32 bindings for CluckingFiles. Standard library only.

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	comctl32 = syscall.NewLazyDLL("comctl32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")

	pRegisterClassExW   = user32.NewProc("RegisterClassExW")
	pCreateWindowExW    = user32.NewProc("CreateWindowExW")
	pDefWindowProcW     = user32.NewProc("DefWindowProcW")
	pGetMessageW        = user32.NewProc("GetMessageW")
	pTranslateMessage   = user32.NewProc("TranslateMessage")
	pDispatchMessageW   = user32.NewProc("DispatchMessageW")
	pPostQuitMessage    = user32.NewProc("PostQuitMessage")
	pSendMessageW       = user32.NewProc("SendMessageW")
	pMoveWindow         = user32.NewProc("MoveWindow")
	pSetWindowTextW     = user32.NewProc("SetWindowTextW")
	pSetFocus           = user32.NewProc("SetFocus")
	pGetFocus           = user32.NewProc("GetFocus")
	pMessageBoxW        = user32.NewProc("MessageBoxW")
	pLoadCursorW        = user32.NewProc("LoadCursorW")
	pLoadIconW          = user32.NewProc("LoadIconW")
	pGetDpiForWindow    = user32.NewProc("GetDpiForWindow")
	pGetKeyState        = user32.NewProc("GetKeyState")
	pInvalidateRect     = user32.NewProc("InvalidateRect")
	pShowWindow         = user32.NewProc("ShowWindow")
	pSetWindowPos       = user32.NewProc("SetWindowPos")
	pCreateFontW        = gdi32.NewProc("CreateFontW")
	pDeleteObject       = gdi32.NewProc("DeleteObject")
	pInitCommonControls = comctl32.NewProc("InitCommonControlsEx")
	pShellExecuteW      = shell32.NewProc("ShellExecuteW")
	pGetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")
	pCreatePopupMenu    = user32.NewProc("CreatePopupMenu")
	pDestroyMenu        = user32.NewProc("DestroyMenu")
	pAppendMenuW        = user32.NewProc("AppendMenuW")
	pTrackPopupMenu     = user32.NewProc("TrackPopupMenu")
	pGetCursorPos       = user32.NewProc("GetCursorPos")
	pSetTimer           = user32.NewProc("SetTimer")
	pGetClientRect      = user32.NewProc("GetClientRect")
	pIsWindowVisible    = user32.NewProc("IsWindowVisible")
	pKillTimer          = user32.NewProc("KillTimer")
)

type HWND = uintptr

const (
	wsOverlappedWindow = 0x00CF0000
	wsVisible          = 0x10000000
	wsChild            = 0x40000000
	wsTabStop          = 0x00010000
	wsClipChildren     = 0x02000000
	wsExClientEdge     = 0x00000200
	cwUseDefault       = 0x80000000

	wmCreate     = 0x0001
	wmDestroy    = 0x0002
	wmSize       = 0x0005
	wmSetFont    = 0x0030
	wmNotify     = 0x004E
	wmKeyDown    = 0x0100
	wmSysKeyDown = 0x0104
	wmDpiChanged = 0x02E0

	ssNoPrefix     = 0x0080
	ssCenterImage  = 0x0200
	ssEndEllipsis  = 0x4000
	ssPathEllipsis = 0x8000

	lvsReport       = 0x0001
	lvsShowSelAlway = 0x0008
	lvsOwnerData    = 0x1000
	lvsExFullRow    = 0x0020
	lvsExDoubleBuf  = 0x00010000

	lvmSetExtStyle    = 0x1036
	lvmInsertColumnW  = 0x1061
	lvmSetColumnWidth = 0x101E
	lvmSetItemCount   = 0x102F
	lvmGetNextItem    = 0x100C
	lvmSetItemState   = 0x102B
	lvmEnsureVisible  = 0x1013
	lvmGetSelCount    = 0x1032

	lvifText     = 0x0001
	lvisFocused  = 0x0001
	lvisSelected = 0x0002
	lvniFocused  = 0x0001
	lvniSelected = 0x0002

	lvcfFmt   = 0x1
	lvcfWidth = 0x2
	lvcfText  = 0x4
	lvcfmtRgt = 0x1

	mbOK           = 0x00
	mbYesNo        = 0x04
	mbIconError    = 0x10
	mbIconQuestion = 0x20
	mbIconWarning  = 0x30
	mbDefButton2   = 0x100
	idYes          = 6

	mfString       = 0x0000
	mfGrayed       = 0x0001
	mfSeparator    = 0x0800
	tpmReturnCmd   = 0x0100
	tpmRightButton = 0x0002

	vkShift           = 0x10
	vkC               = 0x43
	vkH               = 0x48
	vkF               = 0x46
	vkL               = 0x4C
	vkA               = 0x41
	vkF1              = 0x70
	vkF3              = 0x72
	vkF4              = 0x73
	vkF9              = 0x78
	lvnColumnClick    = uint32(0xFFFFFF94) // -108
	vkReturn          = 0x0D
	vkDown            = 0x28
	mbIconInformation = 0x40
	vkV               = 0x56
	vkX               = 0x58
	vkEsc             = 0x1B
	wmTimer           = 0x0113
	mbYesNoCancel     = 0x03
	idNo              = 7
	vkDelete          = 0x2E
	vkApps            = 0x5D
	vkF2              = 0x71
	vkF6              = 0x75
	vkF7              = 0x76
	vkF8              = 0x77
	vkF10             = 0x79
	vkBack            = 0x08
	vkTab             = 0x09
	vkF5              = 0x74
	vkR               = 0x52
	vkCtrl            = 0x11
)

// Notification codes (negative values as the uint32 Windows sends).
var (
	nmDblClk       = uint32(0xFFFFFFFD) // -3
	nmReturn       = uint32(0xFFFFFFFC) // -4
	nmSetFocus     = uint32(0xFFFFFFF9) // -7
	nmRClick       = uint32(0xFFFFFFFB) // -5
	lvnItemChanged = uint32(0xFFFFFF9B) // -101
	lvnGetDispInfo = uint32(0xFFFFFF4F) // -177
	lvnODFindItem  = uint32(0xFFFFFF4D) // -179
)

const lvfiString = 0x0002

type LVFINDINFOW struct {
	Flags       uint32
	Text        *uint16
	LParam      uintptr
	Pt          POINT
	VkDirection uint32
}

type NMLVFINDITEMW struct {
	Hdr   NMHDR
	Start int32
	Info  LVFINDINFOW
}

// ptrString reads a NUL-terminated UTF-16 string of at most max units.
func ptrString(p *uint16, max int) string {
	if p == nil {
		return ""
	}
	var u []uint16
	for i := 0; i < max; i++ {
		c := *(*uint16)(unsafe.Add(unsafe.Pointer(p), 2*i))
		if c == 0 {
			break
		}
		u = append(u, c)
	}
	return syscall.UTF16ToString(u)
}

type POINT struct{ X, Y int32 }

type MSG struct {
	Hwnd    HWND
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
	_       uint32
}

type WNDCLASSEXW struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	IconSm     uintptr
}

type NMHDR struct {
	HwndFrom HWND
	IDFrom   uintptr
	Code     uint32
}

type LVITEMW struct {
	Mask      uint32
	Item      int32
	SubItem   int32
	State     uint32
	StateMask uint32
	Text      *uint16
	TextMax   int32
	Image     int32
	LParam    uintptr
	Indent    int32
	GroupID   int32
	Columns   uint32
	PuColumns uintptr
	PiColFmt  uintptr
	Group     int32
}

type NMLVDISPINFOW struct {
	Hdr  NMHDR
	Item LVITEMW
}

type LVCOLUMNW struct {
	Mask    uint32
	Fmt     int32
	Cx      int32
	Text    *uint16
	TextMax int32
	SubItem int32
	Image   int32
	Order   int32
	CxMin   int32
	CxDef   int32
	CxIdeal int32
}

type INITCOMMONCONTROLSEX struct {
	Size uint32
	ICC  uint32
}

func u16(s string) *uint16 {
	p, _ := syscall.UTF16PtrFromString(s)
	return p
}

func send(h HWND, msg uint32, w, l uintptr) uintptr {
	r, _, _ := pSendMessageW.Call(h, uintptr(msg), w, l)
	return r
}

func setText(h HWND, s string) { pSetWindowTextW.Call(h, uintptr(unsafe.Pointer(u16(s)))) }

func move(h HWND, x, y, w, hh int) {
	pMoveWindow.Call(h, uintptr(x), uintptr(y), uintptr(max(w, 0)), uintptr(max(hh, 0)), 1)
}

func msgBox(owner HWND, text, title string, flags uint32) int {
	r, _, _ := pMessageBoxW.Call(owner, uintptr(unsafe.Pointer(u16(text))), uintptr(unsafe.Pointer(u16(title))), uintptr(flags))
	return int(r)
}

func keyDown(vk int) bool {
	r, _, _ := pGetKeyState.Call(uintptr(vk))
	return int16(r) < 0
}

// writeText copies s into a buffer Windows gave us (owner-data list view).
func writeText(dst *uint16, max int32, s string) {
	if dst == nil || max <= 0 {
		return
	}
	u, _ := syscall.UTF16FromString(s)
	buf := unsafe.Slice(dst, max)
	n := copy(buf, u)
	if n == int(max) {
		buf[max-1] = 0
	}
}

func shellOpen(owner HWND, path string) error {
	r, _, _ := pShellExecuteW.Call(owner, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(path))), 0, 0, 1)
	if r <= 32 {
		return syscall.Errno(r)
	}
	return nil
}
