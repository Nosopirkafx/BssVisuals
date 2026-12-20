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
	mouseInput          = 0
	mouseDown           = 0x0002
	mouseUp             = 0x0004
	mouseWheel          = 0x0800
	mouseMove           = 0x0001
	mouseMoveNoCoalesce = 0x2000
	mouseVirtualDesktop = 0x4000
	mouseAbsolute       = 0x8000
	smVirtualX          = 76
	smVirtualY          = 77
	smVirtualWidth      = 78
	smVirtualHeight     = 79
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

// InventoryMouseMove отправляет событие движения в координатах всех мониторов.
func InventoryMouseMove(pt POINT) bool {
	metric := func(id uintptr) int64 {
		n, _, _ := GetSystemMetrics.Call(id)
		return int64(int32(n))
	}
	x, y := int64(pt.X)-metric(smVirtualX), int64(pt.Y)-metric(smVirtualY)
	width, height := metric(smVirtualWidth), metric(smVirtualHeight)
	if x < 0 || x >= width || y < 0 || y >= height {
		return false
	}
	return submitMouseEvent(mouseEvent{
		kind:  mouseInput,
		x:     int32((2*x + 1) * 65536 / (2 * width)),
		y:     int32((2*y + 1) * 65536 / (2 * height)),
		flags: mouseMove | mouseMoveNoCoalesce | mouseVirtualDesktop | mouseAbsolute,
	})
}

func sendMouseEvent(flags uint32, data int32) bool {
	return submitMouseEvent(mouseEvent{kind: mouseInput, flags: flags, data: data})
}

func submitMouseEvent(input mouseEvent) bool {
	written, _, _ := sendInput.Call(1, uintptr(unsafe.Pointer(&input)), unsafe.Sizeof(input))
	return written == 1
}
