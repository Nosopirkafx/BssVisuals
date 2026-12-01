//go:build windows

package winapi

import (
	"syscall"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
)

var (
	EnumWindows                   = user32.NewProc("EnumWindows")
	IsWindowVisible               = user32.NewProc("IsWindowVisible")
	IsWindow                      = user32.NewProc("IsWindow")
	GetClassNameW                 = user32.NewProc("GetClassNameW")
	GetWindowTextW                = user32.NewProc("GetWindowTextW")
	ShowWindow                    = user32.NewProc("ShowWindow")
	IsIconic                      = user32.NewProc("IsIconic")
	SetForegroundWindow           = user32.NewProc("SetForegroundWindow")
	GetForegroundWindow           = user32.NewProc("GetForegroundWindow")
	BringWindowToTop              = user32.NewProc("BringWindowToTop")
	SwitchToThisWindow            = user32.NewProc("SwitchToThisWindow")
	GetClientRect                 = user32.NewProc("GetClientRect")
	ClientToScreen                = user32.NewProc("ClientToScreen")
	GetDC                         = user32.NewProc("GetDC")
	ReleaseDC                     = user32.NewProc("ReleaseDC")
	RegisterClassExW              = user32.NewProc("RegisterClassExW")
	CreateWindowExW               = user32.NewProc("CreateWindowExW")
	DestroyWindow                 = user32.NewProc("DestroyWindow")
	DefWindowProcW                = user32.NewProc("DefWindowProcW")
	PeekMessageW                  = user32.NewProc("PeekMessageW")
	GetMessageW                   = user32.NewProc("GetMessageW")
	PostThreadMessageW            = user32.NewProc("PostThreadMessageW")
	SetWinEventHook               = user32.NewProc("SetWinEventHook")
	UnhookWinEvent                = user32.NewProc("UnhookWinEvent")
	TranslateMessage              = user32.NewProc("TranslateMessage")
	DispatchMessageW              = user32.NewProc("DispatchMessageW")
	SetLayeredWindowAttributes    = user32.NewProc("SetLayeredWindowAttributes")
	UpdateLayeredWindow           = user32.NewProc("UpdateLayeredWindow")
	SetWindowPos                  = user32.NewProc("SetWindowPos")
	GetSystemMetrics              = user32.NewProc("GetSystemMetrics")
	SetProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	SetProcessDpiAwarenessContext = user32.NewProc("SetProcessDpiAwarenessContext")
	GetWindowLong                 = user32.NewProc("GetWindowLong" + "PtrW")
	SetWindowLong                 = user32.NewProc("SetWindowLong" + "PtrW")
	FindWindowW                   = user32.NewProc("FindWindowW")
	GetAncestor                   = user32.NewProc("GetAncestor")
	EnumChildWindows              = user32.NewProc("EnumChildWindows")
	SetWindowRgn                  = user32.NewProc("SetWindowRgn")
	GetWindowThreadProcessId      = user32.NewProc("GetWindowThreadProcessId")

	FreeConsole        = kernel32.NewProc("FreeConsole")
	GetModuleHandleW   = kernel32.NewProc("GetModuleHandleW")
	GetCurrentThreadId = kernel32.NewProc("GetCurrentThreadId")

	CreateCompatibleDC    = gdi32.NewProc("CreateCompatibleDC")
	BitBlt                = gdi32.NewProc("BitBlt")
	GdiFlush              = gdi32.NewProc("GdiFlush")
	CreateDIBSection      = gdi32.NewProc("CreateDIBSection")
	SelectObject          = gdi32.NewProc("SelectObject")
	DeleteObject          = gdi32.NewProc("DeleteObject")
	DeleteDC              = gdi32.NewProc("DeleteDC")
	CreateFontW           = gdi32.NewProc("CreateFontW")
	SetBkMode             = gdi32.NewProc("SetBkMode")
	SetTextColor          = gdi32.NewProc("SetTextColor")
	TextOutW              = gdi32.NewProc("TextOutW")
	GetTextExtentPoint32W = gdi32.NewProc("GetTextExtentPoint32W")
	CreateRoundRectRgn    = gdi32.NewProc("CreateRoundRectRgn")
)

const (
	WM_QUIT                     = 0x0012
	EVENT_SYSTEM_FOREGROUND     = 0x0003
	EVENT_SYSTEM_MINIMIZESTART  = 0x0016
	EVENT_SYSTEM_MINIMIZEEND    = 0x0017
	EVENT_OBJECT_LOCATIONCHANGE = 0x800B
	WINEVENT_OUTOFCONTEXT       = 0

	SW_HIDE           = 0
	SW_SHOW           = 5
	SW_RESTORE        = 9
	SW_SHOWNOACTIVATE = 4

	WS_POPUP       = 0x80000000
	WS_CAPTION     = 0x00C00000
	WS_THICKFRAME  = 0x00040000
	WS_MINIMIZEBOX = 0x00020000
	WS_MAXIMIZEBOX = 0x00010000
	WS_SYSMENU     = 0x00080000

	WS_EX_LAYERED     = 0x00080000
	WS_EX_TRANSPARENT = 0x00000020
	WS_EX_TOPMOST     = 0x00000008
	WS_EX_TOOLWINDOW  = 0x00000080
	WS_EX_NOACTIVATE  = 0x08000000

	GWL_STYLE   = ^uintptr(15) // -16
	GWL_EXSTYLE = ^uintptr(19) // -20

	HWND_TOPMOST     = ^uintptr(0)
	SWP_NOSIZE       = 0x0001
	SWP_NOMOVE       = 0x0002
	SWP_NOZORDER     = 0x0004
	SWP_NOACTIVATE   = 0x0010
	SWP_FRAMECHANGED = 0x0020
	SWP_SHOWWINDOW   = 0x0040

	LWA_ALPHA    = 0x00000002
	ULW_ALPHA    = 0x00000002
	AC_SRC_OVER  = 0x00
	AC_SRC_ALPHA = 0x01

	DIB_RGB_COLORS = 0
	SRCCOPY        = 0x00cc0020
	BI_RGB         = 0

	TRANSPARENT = 1
	PM_REMOVE   = 0x0001

	SM_CXSCREEN = 0
	SM_CYSCREEN = 1

	GA_ROOT = 2

	FW_SEMIBOLD         = 600
	DEFAULT_CHARSET     = 1
	OUT_DEFAULT_PRECIS  = 0
	CLIP_DEFAULT_PRECIS = 0
	ANTIALIASED_QUALITY = 4
	DEFAULT_PITCH       = 0
	FF_DONTCARE         = 0
)

type RECT struct {
	Left, Top, Right, Bottom int32
}

type POINT struct {
	X, Y int32
}

type SIZE struct {
	CX, CY int32
}

type MSG struct {
	Hwnd    uintptr
	Message uint32
	_       uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      POINT
}

type WNDCLASSEXW struct {
	CbSize        uint32
	Style         uint32
	LpfnWndProc   uintptr
	CbClsExtra    int32
	CbWndExtra    int32
	HInstance     uintptr
	HIcon         uintptr
	HCursor       uintptr
	HbrBackground uintptr
	LpszMenuName  *uint16
	LpszClassName *uint16
	HIconSm       uintptr
}

type BITMAPINFOHEADER struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type BITMAPINFO struct {
	BmiHeader BITMAPINFOHEADER
	BmiColors [1]uint32
}

type BLENDFUNCTION struct {
	BlendOp             byte
	BlendFlags          byte
	SourceConstantAlpha byte
	AlphaFormat         byte
}

// SetDPIAware включает per-monitor v2, чтобы координаты окон были в физических пикселях.
func SetDPIAware() {
	const perMonitorV2 = ^uintptr(3) // -4
	if r, _, _ := SetProcessDpiAwarenessContext.Call(perMonitorV2); r != 0 {
		return
	}
	SetProcessDPIAware.Call()
}
