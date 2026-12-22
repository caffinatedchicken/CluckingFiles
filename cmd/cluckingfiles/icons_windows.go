package main

import (
	"unsafe"

	"github.com/caffinatedchicken/CluckingFiles/internal/icons"
	"github.com/caffinatedchicken/CluckingFiles/internal/theme"
)

// ---- file-type glyphs in the lists ----
//
// One image list shared by both panes, rebuilt when the skin or the screen
// scaling changes. Each glyph becomes a 32-bit icon with its own alpha
// (CreateIconIndirect) – documented and DPI-independent.

var (
	pImageListCreate  = comctl32.NewProc("ImageList_Create")
	pImageListReplace = comctl32.NewProc("ImageList_ReplaceIcon")
	pImageListDestroy = comctl32.NewProc("ImageList_Destroy")
	pCreateIconInd    = user32.NewProc("CreateIconIndirect")
	pDestroyIcon      = user32.NewProc("DestroyIcon")
	pCreateDIBSection = gdi32.NewProc("CreateDIBSection")
	pCreateBitmap     = gdi32.NewProc("CreateBitmap")
	imageList         uintptr
)

const (
	lvmSetImageList = 0x1003
	lvsilSmall      = 1
	lvifImage       = 0x2
)

type bitmapInfoHeader struct {
	Size          uint32
	Width, Height int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPels, YPels  int32
	ClrUsed       uint32
	ClrImportant  uint32
}

type iconInfo struct {
	FIcon    int32
	XHot     uint32
	YHot     uint32
	HbmMask  uintptr
	HbmColor uintptr
}

// glyphIcon turns 0xRRGGBB-tinted NRGBA pixels into an HICON.
func glyphIcon(pix []byte, size int) uintptr {
	bih := bitmapInfoHeader{Width: int32(size), Height: -int32(size), Planes: 1, BitCount: 32}
	bih.Size = uint32(unsafe.Sizeof(bih))
	var bits uintptr
	color, _, _ := pCreateDIBSection.Call(0, uintptr(unsafe.Pointer(&bih)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if color == 0 || bits == 0 {
		return 0
	}
	defer pDeleteObject.Call(color)
	dst := unsafe.Slice((*byte)(unsafe.Pointer(bits)), size*size*4)
	for i := 0; i+3 < len(pix) && i+3 < len(dst); i += 4 { // RGBA → BGRA, straight alpha (as icons use)
		dst[i], dst[i+1], dst[i+2], dst[i+3] = pix[i+2], pix[i+1], pix[i], pix[i+3]
	}
	mask, _, _ := pCreateBitmap.Call(uintptr(size), uintptr(size), 1, 1, 0)
	defer pDeleteObject.Call(mask)
	ii := iconInfo{FIcon: 1, HbmMask: mask, HbmColor: color}
	h, _, _ := pCreateIconInd.Call(uintptr(unsafe.Pointer(&ii)))
	return h
}

// applyIcons builds the glyph list for the current skin and scaling and
// gives it to both panes.
func applyIcons() {
	size := icons.SizeFor(dpi)
	var bg, fg uint32
	if t := curTheme; t != nil {
		bg, fg = t.Surface, t.Text
	} else {
		b, _, _ := pGetSysColor.Call(5) // COLOR_WINDOW
		f, _, _ := pGetSysColor.Call(8) // COLOR_WINDOWTEXT
		bg, fg = theme.FromCOLORREF(uint32(b)), theme.FromCOLORREF(uint32(f))
	}
	il, _, _ := pImageListCreate.Call(uintptr(size), uintptr(size), 0x20, uintptr(len(icons.Names)), 0) // ILC_COLOR32
	if il == 0 {
		return
	}
	for _, n := range icons.Names {
		img, err := icons.ForSurface(n, size, bg, fg)
		var h uintptr
		if err == nil {
			h = glyphIcon(img.Pix, size)
		}
		if h == 0 { // keep indexes aligned even if one glyph fails
			img, _ := icons.Load("file", size)
			if img != nil {
				h = glyphIcon(img.Pix, size)
			}
		}
		pImageListReplace.Call(il, ^uintptr(0), h)
		if h != 0 {
			pDestroyIcon.Call(h)
		}
	}
	for _, p := range panes {
		if p != nil {
			send(p.list, lvmSetImageList, lvsilSmall, il)
		}
	}
	if imageList != 0 {
		pImageListDestroy.Call(imageList)
	}
	imageList = il
	toolbarIcons()
}
