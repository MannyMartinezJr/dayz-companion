package main

import (
	"errors"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// The picture is copied from the desktop, the way a screenshot tool does it.
// Nothing here opens, attaches to or reads the memory of the game.

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")

	findWindow     = user32.NewProc("FindWindowW")
	foreground     = user32.NewProc("GetForegroundWindow")
	windowText     = user32.NewProc("GetWindowTextW")
	clientRect     = user32.NewProc("GetClientRect")
	clientToScreen = user32.NewProc("ClientToScreen")
	getDC          = user32.NewProc("GetDC")
	releaseDC      = user32.NewProc("ReleaseDC")
	threadDpi      = user32.NewProc("SetThreadDpiAwarenessContext")
	createDC       = gdi32.NewProc("CreateCompatibleDC")
	deleteDC       = gdi32.NewProc("DeleteDC")
	createDIB      = gdi32.NewProc("CreateDIBSection")
	selectObject   = gdi32.NewProc("SelectObject")
	deleteObject   = gdi32.NewProc("DeleteObject")
	bitBlt         = gdi32.NewProc("BitBlt")
	setPriority    = kernel32.NewProc("SetThreadPriority")
	currentThread  = kernel32.NewProc("GetCurrentThread")
)

// quietThread puts the calling thread below the game and in real screen pixels.
func quietThread() {
	h, _, _ := currentThread.Call()
	setPriority.Call(h, ^uintptr(1)) // THREAD_PRIORITY_LOWEST
	if threadDpi.Find() == nil {
		threadDpi.Call(^uintptr(3)) // per monitor aware, version 2
	}
}

func isGameTitle(s string) bool {
	s = strings.TrimSpace(s)
	return strings.EqualFold(s, "DayZ") || strings.EqualFold(s, "DayZ Experimental")
}

func gameWindow() (uintptr, error) {
	h, _, _ := foreground.Call()
	if h != 0 {
		var b [64]uint16
		windowText.Call(h, uintptr(unsafe.Pointer(&b[0])), uintptr(len(b)))
		if isGameTitle(windows.UTF16ToString(b[:])) {
			return h, nil
		}
	}
	for _, t := range []string{"DayZ", "DayZ Experimental"} {
		n, _ := windows.UTF16PtrFromString(t)
		if h, _, _ := findWindow.Call(0, uintptr(unsafe.Pointer(n))); h != 0 {
			return 0, errBackground
		}
	}
	return 0, errNoGame
}

type bitmapInfo struct {
	size                   uint32
	w, h                   int32
	planes, bits           uint16
	compression, imageSize uint32
	xppm, yppm             int32
	used, important        uint32
	colors                 [1]uint32
}

func grabGame() (*picture, error) {
	hwnd, err := gameWindow()
	if err != nil {
		return nil, err
	}
	var r struct{ l, t, r, b int32 }
	var at struct{ x, y int32 }
	if ok, _, _ := clientRect.Call(hwnd, uintptr(unsafe.Pointer(&r))); ok == 0 {
		return nil, errNoGame
	}
	clientToScreen.Call(hwnd, uintptr(unsafe.Pointer(&at)))
	w, h := int(r.r-r.l), int(r.b-r.t)
	if w < 640 || h < 360 || w > 16384 || h > 16384 {
		return nil, errBackground
	}
	failed := errors.New("Windows would not share a picture of the screen.")
	screen, _, _ := getDC.Call(0)
	if screen == 0 {
		return nil, failed
	}
	defer releaseDC.Call(0, screen)
	mem, _, _ := createDC.Call(screen)
	if mem == 0 {
		return nil, failed
	}
	defer deleteDC.Call(mem)
	bi := bitmapInfo{w: int32(w), h: -int32(h), planes: 1, bits: 32}
	bi.size = 40
	var bits unsafe.Pointer
	bmp, _, _ := createDIB.Call(screen, uintptr(unsafe.Pointer(&bi)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bmp == 0 || bits == nil {
		return nil, failed
	}
	defer deleteObject.Call(bmp)
	old, _, _ := selectObject.Call(mem, bmp)
	const srcCopy = 0x00CC0020
	ok, _, _ := bitBlt.Call(mem, 0, 0, uintptr(w), uintptr(h), screen, uintptr(at.x), uintptr(at.y), srcCopy)
	selectObject.Call(mem, old)
	if ok == 0 {
		return nil, failed
	}
	return fromScreen(w, h, unsafe.Slice((*byte)(bits), 4*w*h))
}
