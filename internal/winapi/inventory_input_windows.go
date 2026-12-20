//go:build windows

package winapi

import "unsafe"

var (
	setCursorPos = user32.NewProc("SetCursorPos")
	windowAt     = user32.NewProc("WindowFromPoint")
	asyncKey     = user32.NewProc("GetAsyncKeyState")
	sendInput    = user32.NewProc("SendInput")
)

const (
	mouseInput = 0
	mouseDown  = 0x0002
	mouseUp    = 0x0004
	mouseWheel = 0x0800
)

type mouseEvent struct {
	kind  uint32
	_     uint32
	x, y  int32
	data  int32
	flags uint32
	time  uint32
	_     uint32
	extra uintptr
}

func CursorPosition() (POINT, bool) {
	var pt POINT
	ok, _, _ := getCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	return pt, ok != 0
}

func MoveCursor(pt POINT) bool {
	ok, _, _ := setCursorPos.Call(uintptr(pt.X), uintptr(pt.Y))
	return ok != 0
}

func MouseTarget(pt POINT) uintptr {
	packed := uint64(uint32(pt.X)) | uint64(uint32(pt.Y))<<32
	hwnd, _, _ := windowAt.Call(uintptr(packed))
	root, _, _ := GetAncestor.Call(hwnd, GA_ROOT)
	return root
}

func EscapeHeld() bool {
	state, _, _ := asyncKey.Call(0x1b)
	return state&0x8000 != 0
}

// InventoryMouse посылает только одну прокрутку или один левый клик.
func InventoryMouse(wheel int32) bool {
	events := [2]mouseEvent{{kind: mouseInput, flags: mouseDown}, {kind: mouseInput, flags: mouseUp}}
	n := uintptr(2)
	if wheel != 0 {
		events[0] = mouseEvent{kind: mouseInput, flags: mouseWheel, data: wheel}
		n = 1
	}
	written, _, _ := sendInput.Call(n, uintptr(unsafe.Pointer(&events[0])), unsafe.Sizeof(events[0]))
	if n == 2 && written == 1 {
		sendInput.Call(1, uintptr(unsafe.Pointer(&events[1])), unsafe.Sizeof(events[1]))
	}
	return written == n
}
