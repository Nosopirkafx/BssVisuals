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

func InventoryMouseButton(down bool) bool {
	if down {
		return sendMouseEvent(mouseDown, 0)
	}
	return sendMouseEvent(mouseUp, 0)
}

func InventoryMouseWheel(delta int32) bool {
	return sendMouseEvent(mouseWheel, delta)
}

func sendMouseEvent(flags uint32, data int32) bool {
	input := mouseEvent{kind: mouseInput, flags: flags, data: data}
	written, _, _ := sendInput.Call(1, uintptr(unsafe.Pointer(&input)), unsafe.Sizeof(input))
	return written == 1
}
