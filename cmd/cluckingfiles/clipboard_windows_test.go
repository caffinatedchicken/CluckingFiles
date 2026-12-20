package main

import (
	"path/filepath"
	"testing"
	"unsafe"
)

// Round trip through the real Windows clipboard: what clipWrite puts there
// must come back from clipRead (and is what Explorer reads, CF_HDROP).
func TestClipboardRoundTrip(t *testing.T) {
	inst, _, _ := pGetModuleHandleW.Call(0)
	owner, _, _ := pCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0, 0, 0, 0, 0, 0, 0, 0, inst, 0)
	if owner == 0 {
		t.Skip("cannot create a window here")
	}
	defer pDestroyWindow.Call(owner)
	want := []string{filepath.Join(t.TempDir(), "æøå test.txt"), `C:\Cftest\b.bin`}
	if err := clipWrite(owner, want, true); err != nil {
		t.Skip("no clipboard in this session:", err)
	}
	r, _, _ := pIsClipFmtAvail.Call(cfHDrop)
	if r == 0 {
		t.Fatal("CF_HDROP not available right after writing it")
	}
	got, move, err := clipRead(owner)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("got %q, want %q", got, want)
	}
	if !move {
		t.Fatal("cut not reported as move")
	}
}
