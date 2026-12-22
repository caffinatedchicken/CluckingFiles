package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/servers"
)

// ---- SSH servers (Shift+F9 / Network menu) ----
//
// Bookmarks for the user's own servers. Opening one starts Windows' own
// ssh.exe in a terminal; CluckingFiles opens no connection and never sees a
// password.

func sshExe() string {
	if p, err := exec.LookPath("ssh.exe"); err == nil {
		return p
	}
	p := filepath.Join(os.Getenv("SystemRoot"), "System32", "OpenSSH", "ssh.exe")
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return ""
}

func sshMenu(p *pane) {
	defer focusActive()
	menu, _, _ := pCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer pDestroyMenu.Call(menu)
	rm, _, _ := pCreatePopupMenu.Call()
	for i, s := range cfg.Servers {
		sub, _, _ := pCreatePopupMenu.Call()
		pAppendMenuW.Call(sub, mfString, uintptr(100+2*i), uintptr(unsafe.Pointer(u16(tr("ssh.open")))))
		pAppendMenuW.Call(sub, mfString, uintptr(101+2*i), uintptr(unsafe.Pointer(u16(tr("ssh.apt")))))
		label := fmt.Sprintf("&%d  %s   (%s)", (i+1)%10, s.Name, s.Dest())
		pAppendMenuW.Call(menu, mfString|0x10, sub, uintptr(unsafe.Pointer(u16(label))))
		pAppendMenuW.Call(rm, mfString, uintptr(500+i), uintptr(unsafe.Pointer(u16(s.Name+"  ("+s.Dest()+")"))))
	}
	if len(cfg.Servers) == 0 {
		pAppendMenuW.Call(menu, mfString|mfGrayed, 0, uintptr(unsafe.Pointer(u16(tr("ssh.none")))))
	}
	pAppendMenuW.Call(menu, mfSeparator, 0, 0)
	pAppendMenuW.Call(menu, mfString, 1, uintptr(unsafe.Pointer(u16(tr("ssh.add")))))
	if len(cfg.Servers) > 0 {
		pAppendMenuW.Call(menu, mfString|0x10, rm, uintptr(unsafe.Pointer(u16(tr("bm.remove")))))
	} else {
		pDestroyMenu.Call(rm)
	}
	var r [4]int32
	pGetWindowRect.Call(p.list, uintptr(unsafe.Pointer(&r)))
	cmd, _, _ := pTrackPopupMenu.Call(menu, tpmReturnCmd|tpmRightButton, uintptr(r[0]+int32(scale(20))), uintptr(r[1]+int32(scale(20))), 0, mainWnd, 0)
	n := uintptr(len(cfg.Servers))
	switch {
	case cmd == 1:
		addServer()
	case cmd >= 100 && cmd < 100+2*n:
		i := (cmd - 100) / 2
		command := ""
		if (cmd-100)%2 == 1 {
			command = servers.AptUpgrade + servers.Pause
		}
		launchSSH(cfg.Servers[i], command)
	case cmd >= 500 && cmd < 500+n:
		name := cfg.Servers[cmd-500].Name
		cfg.Servers = append(cfg.Servers[:cmd-500], cfg.Servers[cmd-500+1:]...)
		saveState()
		setText(statusLbl, fmt.Sprintf(tr("ssh.removed"), name))
	}
}

func addServer() {
	if len(cfg.Servers) >= 20 {
		setText(statusLbl, tr("ssh.full"))
		return
	}
	name, ok := askName(mainWnd, tr("ssh.title"), tr("ssh.askname"), fmt.Sprintf("Kimsufi %d", len(cfg.Servers)+1), 0)
	if !ok || strings.TrimSpace(name) == "" {
		return
	}
	dest := ""
	for {
		d, ok := askName(mainWnd, tr("ssh.title"), fmt.Sprintf(tr("ssh.askdest"), name), dest, 0)
		if !ok {
			return
		}
		s, err := servers.Parse(d)
		if err == nil {
			s.Name = strings.TrimSpace(name)
			cfg.Servers = append(cfg.Servers, s)
			saveState()
			setText(statusLbl, fmt.Sprintf(tr("ssh.added"), s.Name, s.Dest()))
			return
		}
		msgBox(mainWnd, tr("ssh.bad")+"\n\n"+err.Error(), tr("ssh.title"), mbOK|mbIconWarning)
		dest = d
	}
}

func launchSSH(s servers.Server, command string) {
	ssh := sshExe()
	if ssh == "" {
		msgBox(mainWnd, tr("ssh.missing"), tr("ssh.title"), mbOK|mbIconWarning)
		return
	}
	args := servers.Quote(servers.SSHArgs(s, command))
	exe, params := ssh, args
	if wt, err := exec.LookPath("wt.exe"); err == nil {
		// Windows Terminal treats ";" as its own separator; the commands we
		// build never contain one (servers.Pause), and names cannot either.
		exe = wt
		params = "new-tab --title " + servers.Quote([]string{strings.ReplaceAll(s.Name, ";", ",")}) + " " + servers.Quote([]string{ssh}) + " " + args
	}
	r, _, _ := pShellExecuteW.Call(mainWnd, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(exe))),
		uintptr(unsafe.Pointer(u16(params))), 0, 1)
	if r <= 32 {
		msgBox(mainWnd, errText("err.open", exe, fmt.Errorf("ShellExecute %d", r)), tr("ssh.title"), mbOK|mbIconError)
		return
	}
	setText(statusLbl, fmt.Sprintf(tr("ssh.started"), s.Name, s.Dest()))
}
