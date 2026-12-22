package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/bawk"
	"github.com/caffinatedchicken/CluckingFiles/internal/listing"
)

// ---- CLUCKIFY integration (optional, read-only towards CLUCKIFY) ----
//
// CluckingFiles asks CLUCKIFY's service for its status over the local named
// pipe with the read-only "status" operation, after checking that the pipe
// really belongs to the CLUCKIFY service process. It never sends a request
// that changes anything. No network code is involved.

const (
	clServiceName = "CluckifyService"
	clPipeName    = `\\.\pipe\cluckify-svc`
	clTimer       = 8
)

var (
	advapi32               = syscall.NewLazyDLL("advapi32.dll")
	pOpenSCManagerW        = advapi32.NewProc("OpenSCManagerW")
	pOpenServiceW          = advapi32.NewProc("OpenServiceW")
	pQueryServiceStatusEx  = advapi32.NewProc("QueryServiceStatusEx")
	pCloseServiceHandle    = advapi32.NewProc("CloseServiceHandle")
	pGetNamedPipeServerPID = kernel32.NewProc("GetNamedPipeServerProcessId")
	clLbl                  HWND
	clResult               = make(chan clAnswer, 1)
	clTicks                int
	clLast                 clAnswer
)

type clAnswer struct {
	state  string // "none", "stopped", "running", "noanswer"
	status bawk.ClStatus
	err    error
}

func clServiceState() (string, uint32) {
	scm, _, _ := pOpenSCManagerW.Call(0, 0, 0x0001) // SC_MANAGER_CONNECT
	if scm == 0 {
		return "noanswer", 0
	}
	defer pCloseServiceHandle.Call(scm)
	h, _, _ := pOpenServiceW.Call(scm, uintptr(unsafe.Pointer(u16(clServiceName))), 0x0004) // SERVICE_QUERY_STATUS
	if h == 0 {
		return "none", 0
	}
	defer pCloseServiceHandle.Call(h)
	var ss [9]uint32 // SERVICE_STATUS_PROCESS
	var need uint32
	if r, _, _ := pQueryServiceStatusEx.Call(h, 0, uintptr(unsafe.Pointer(&ss)), unsafe.Sizeof(ss), uintptr(unsafe.Pointer(&need))); r == 0 {
		return "noanswer", 0
	}
	if ss[1] == 4 { // SERVICE_RUNNING
		return "running", ss[7]
	}
	return "stopped", 0
}

// queryCluckify runs on a worker goroutine.
func queryCluckify() clAnswer {
	state, pid := clServiceState()
	if state != "running" {
		return clAnswer{state: state}
	}
	h, err := syscall.CreateFile(u16(clPipeName), syscall.GENERIC_READ|syscall.GENERIC_WRITE, 0, nil,
		syscall.OPEN_EXISTING, 0x00100000|0x00010000, 0) // SECURITY_SQOS_PRESENT | SECURITY_IDENTIFICATION
	if err != nil {
		return clAnswer{state: "noanswer", err: err}
	}
	done := make(chan struct{})
	defer close(done)
	go func() {
		select {
		case <-done:
		case <-time.After(20 * time.Second):
			syscall.CloseHandle(h)
		}
	}()
	defer syscall.CloseHandle(h)
	var spid uint32
	if r, _, _ := pGetNamedPipeServerPID.Call(uintptr(h), uintptr(unsafe.Pointer(&spid))); r == 0 || spid != pid {
		return clAnswer{state: "noanswer", err: errors.New("the pipe does not belong to the CLUCKIFY service")}
	}
	var n uint32
	if err := syscall.WriteFile(h, []byte(`{"v":1,"op":"status"}`+"\n"), &n, nil); err != nil {
		return clAnswer{state: "noanswer", err: err}
	}
	var data []byte
	buf := make([]byte, 64<<10)
	for len(data) < 4<<20 {
		var got uint32
		err := syscall.ReadFile(h, buf, &got, nil)
		data = append(data, buf[:got]...)
		if i := strings.IndexByte(string(data), '\n'); i >= 0 {
			data = data[:i]
			break
		}
		if err != nil || got == 0 {
			break
		}
	}
	st, err := bawk.ParseStatus(data)
	if err != nil || !st.OK {
		if err == nil {
			err = errors.New(st.Error)
		}
		return clAnswer{state: "noanswer", err: err}
	}
	return clAnswer{state: "running", status: st}
}

func startCluckifyLamp(h HWND) {
	clLbl = child(h, "STATIC", ssNoPrefix|ssCenterImage|ssEndEllipsis|0x2, 0, 302) // SS_RIGHT
	pShowWindow.Call(clLbl, 0)
	pSetTimer.Call(h, clTimer, 1000, 0)
	clTicks = 0
	go func() { clResult <- queryCluckify() }()
}

// cluckifyTick runs every second on the UI thread.
func cluckifyTick() {
	select {
	case a := <-clResult:
		clLast = a
		showLamp(a)
	default:
	}
	clTicks++
	if clTicks%60 == 0 && !cfg.HideCluckify {
		go func() {
			select {
			case clResult <- queryCluckify():
			default:
			}
		}()
	}
}

func showLamp(a clAnswer) {
	if cfg.HideCluckify || a.state == "none" {
		pShowWindow.Call(clLbl, 0)
		relayout()
		return
	}
	var t string
	switch a.state {
	case "stopped":
		t = tr("cl.stopped")
	case "noanswer":
		t = tr("cl.noanswer")
	default:
		b, bl, at := a.status.Summary()
		t = fmt.Sprintf(tr("cl.running"), b, bl)
		if at > 0 {
			t += " · " + fmt.Sprintf(tr("cl.attention"), at)
		}
	}
	setText(clLbl, t)
	pShowWindow.Call(clLbl, 5)
	relayout()
}

func relayout() {
	var r [4]int32
	pGetClientRect.Call(mainWnd, uintptr(unsafe.Pointer(&r)))
	layout(int(r[2]), int(r[3]))
}

// ---- Start via CLUCKIFY proxy: a desktop shortcut with the app's own proxy flags ----

func startViaProxy(p *pane) {
	defer focusActive()
	e, full, ok := focusedEntry(p)
	if !ok || !strings.EqualFold(filepath.Ext(e.Name), ".exe") {
		setText(statusLbl, tr("px.notexe"))
		return
	}
	if p.search != nil {
		full = filepath.Join(p.search.root, e.Name)
	}
	if bawk.Classify(full) == bawk.Firefox {
		_, err := bawk.Build(full, "127.0.0.1:1")
		msgBox(mainWnd, tr("px.firefox")+"\n\n"+err.Error(), tr("px.title"), mbOK|mbIconInformation)
		return
	}
	def := "127.0.0.1:3686"
	if b, ok := clLast.status.BindingFor(full); ok && b.Endpoint != "" {
		def = b.Endpoint
	}
	var ep string
	for {
		s, ok := askName(mainWnd, tr("px.title"), fmt.Sprintf(tr("px.port"), listing.Visible(e.Name)), def, 0)
		if !ok {
			return
		}
		var err error
		if ep, err = bawk.ParseEndpoint(s); err == nil {
			break
		}
		msgBox(mainWnd, tr("px.badport")+"\n\n"+err.Error(), tr("px.title"), mbOK|mbIconWarning)
		def = s
	}
	sc, err := bawk.Build(full, ep)
	if bawk.IsUnknown(err) {
		if askChoiceSafe(mainWnd, tr("px.title"), fmt.Sprintf(tr("px.unknown"), listing.Visible(e.Name)), []string{tr("cancel"), tr("px.anyway")}, 0) != 1 {
			return
		}
		sc, err = bawk.BuildAnyway(full, ep), nil
	}
	if err != nil {
		msgBox(mainWnd, err.Error(), tr("px.title"), mbOK|mbIconWarning)
		return
	}
	desk := desktopDir()
	if desk == "" {
		msgBox(mainWnd, tr("px.nodesk"), tr("px.title"), mbOK|mbIconWarning)
		return
	}
	_, port, _ := strings.Cut(ep, "]:")
	if port == "" {
		_, port, _ = strings.Cut(ep, ":")
	}
	name := strings.TrimSuffix(e.Name, filepath.Ext(e.Name))
	lnk := filepath.Join(desk, fmt.Sprintf("%s (CLUCKIFY %s).lnk", name, port))
	for k := 2; ; k++ {
		if _, err := os.Lstat(lnk); err != nil {
			break // free name – never overwrite
		}
		lnk = filepath.Join(desk, fmt.Sprintf("%s (CLUCKIFY %s) (%d).lnk", name, port, k))
	}
	sc.Description = fmt.Sprintf("%s via CLUCKIFY proxy %s (CluckingFiles)", name, ep)
	if err := writeShortcut(lnk, sc); err != nil {
		msgBox(mainWnd, errText("px.failed", lnk, err), tr("px.title"), mbOK|mbIconWarning)
		return
	}
	msg := fmt.Sprintf(tr("px.made"), filepath.Base(lnk), sc.Args)
	switch {
	case clLast.state == "none" || clLast.state == "":
		msg += "\n\n" + tr("px.nocl")
	case sc.BoundExe == "":
		msg += "\n\n" + tr("px.bindupd")
	default:
		if b, ok := clLast.status.BindingFor(sc.BoundExe); ok && b.Kind == "proxy" && strings.EqualFold(b.Endpoint, ep) {
			msg += "\n\n" + fmt.Sprintf(tr("px.bound"), ep)
		} else if ok && b.Kind == "proxy" {
			msg += "\n\n" + fmt.Sprintf(tr("px.otherport"), b.Endpoint, ep)
		} else {
			msg += "\n\n" + fmt.Sprintf(tr("px.notbound"), listing.Visible(e.Name), ep)
		}
	}
	msgBox(mainWnd, msg, tr("px.title"), mbOK|mbIconInformation)
	for _, q := range panes {
		if strings.EqualFold(q.path, desk) {
			refresh(q)
		}
	}
}

// ---- COM: IShellLinkW + IPersistFile ----

type guid struct {
	D1     uint32
	D2, D3 uint16
	D4     [8]byte
}

var (
	ole32                 = syscall.NewLazyDLL("ole32.dll")
	pCoInitializeEx       = ole32.NewProc("CoInitializeEx")
	pCoCreateInstance     = ole32.NewProc("CoCreateInstance")
	pCoTaskMemFree        = ole32.NewProc("CoTaskMemFree")
	pSHGetKnownFolderPath = syscall.NewLazyDLL("shell32.dll").NewProc("SHGetKnownFolderPath")
	clsidShellLink        = guid{0x00021401, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidShellLinkW         = guid{0x000214F9, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	iidPersistFile        = guid{0x0000010B, 0, 0, [8]byte{0xC0, 0, 0, 0, 0, 0, 0, 0x46}}
	folderDesktop         = guid{0xB4BFCC3A, 0xDB2C, 0x424C, [8]byte{0xB0, 0x29, 0x7F, 0xE9, 0x9A, 0x87, 0xC6, 0x41}}
	comReady              bool
)

func comCall(obj uintptr, idx int, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	fn := *(*uintptr)(unsafe.Pointer(vtbl + uintptr(idx)*unsafe.Sizeof(uintptr(0))))
	r, _, _ := syscall.SyscallN(fn, append([]uintptr{obj}, args...)...)
	return r
}

func desktopDir() string {
	var p *uint16
	if r, _, _ := pSHGetKnownFolderPath.Call(uintptr(unsafe.Pointer(&folderDesktop)), 0, 0, uintptr(unsafe.Pointer(&p))); r != 0 {
		return ""
	}
	defer pCoTaskMemFree.Call(uintptr(unsafe.Pointer(p)))
	return syscall.UTF16ToString(unsafe.Slice(p, 32768))
}

func writeShortcut(path string, s bawk.Shortcut) error {
	if !comReady {
		pCoInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED (UI thread)
		comReady = true
	}
	var sl uintptr
	if hr, _, _ := pCoCreateInstance.Call(uintptr(unsafe.Pointer(&clsidShellLink)), 0, 1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(&iidShellLinkW)), uintptr(unsafe.Pointer(&sl))); hr != 0 {
		return fmt.Errorf("CoCreateInstance 0x%X", uint32(hr))
	}
	defer comCall(sl, 2)                                        // Release
	comCall(sl, 20, uintptr(unsafe.Pointer(u16(s.Target))))     // SetPath
	comCall(sl, 11, uintptr(unsafe.Pointer(u16(s.Args))))       // SetArguments
	comCall(sl, 9, uintptr(unsafe.Pointer(u16(s.WorkDir))))     // SetWorkingDirectory
	comCall(sl, 7, uintptr(unsafe.Pointer(u16(s.Description)))) // SetDescription
	comCall(sl, 17, uintptr(unsafe.Pointer(u16(s.Target))), 0)  // SetIconLocation
	var pf uintptr
	if hr := comCall(sl, 0, uintptr(unsafe.Pointer(&iidPersistFile)), uintptr(unsafe.Pointer(&pf))); hr != 0 {
		return fmt.Errorf("QueryInterface(IPersistFile) 0x%X", uint32(hr))
	}
	defer comCall(pf, 2)
	if hr := comCall(pf, 6, uintptr(unsafe.Pointer(u16(path))), 1); hr != 0 { // Save
		return fmt.Errorf("save 0x%X", uint32(hr))
	}
	if _, err := os.Stat(path); err != nil {
		return err
	}
	return nil
}
