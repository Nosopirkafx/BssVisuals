//go:build windows

package winapi

import (
	"syscall"
)

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")
	iphlpapi = syscall.NewLazyDLL("iphlpapi.dll")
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
	TranslateMessage              = user32.NewProc("TranslateMessage")
	DispatchMessageW              = user32.NewProc("DispatchMessageW")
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

	GetModuleHandleW = kernel32.NewProc("GetModuleHandleW")

	StartTraceW    = advapi32.NewProc("StartTraceW")
	ControlTraceW  = advapi32.NewProc("ControlTraceW")
	EnableTraceEx2 = advapi32.NewProc("EnableTraceEx2")
	OpenTraceW     = advapi32.NewProc("OpenTraceW")
	ProcessTrace   = advapi32.NewProc("ProcessTrace")
	CloseTrace     = advapi32.NewProc("CloseTrace")

	GetExtendedUdpTable = iphlpapi.NewProc("GetExtendedUdpTable")
	IcmpCreateFile      = iphlpapi.NewProc("IcmpCreateFile")
	IcmpSendEcho        = iphlpapi.NewProc("IcmpSendEcho")
	IcmpCloseHandle     = iphlpapi.NewProc("IcmpCloseHandle")

	CreateCompatibleDC    = gdi32.NewProc("CreateCompatibleDC")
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

	ULW_ALPHA    = 0x00000002
	AC_SRC_OVER  = 0x00
	AC_SRC_ALPHA = 0x01

	DIB_RGB_COLORS = 0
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

// ETW / IP helper constants.
const (
	ERROR_ACCESS_DENIED          = 5
	ERROR_ALREADY_EXISTS         = 183
	ERROR_INSUFFICIENT_BUFFER    = 122
	ERROR_WMI_INSTANCE_NOT_FOUND = 4201

	EVENT_TRACE_CONTROL_STOP   = 1
	EVENT_TRACE_REAL_TIME_MODE = 0x00000100

	PROCESS_TRACE_MODE_REAL_TIME    = 0x00000100
	PROCESS_TRACE_MODE_EVENT_RECORD = 0x10000000

	WNODE_FLAG_TRACED_GUID = 0x00020000

	EVENT_CONTROL_CODE_ENABLE_PROVIDER = 1

	UDP_TABLE_OWNER_PID = 1
	AF_INET             = 2
	IP_SUCCESS          = 0

	// Microsoft-Windows-DXGI Present events and keyword.
	DXGIKeyword                = 0x8000000000000002
	DXGIPresentStart           = 0x002a
	DXGIPresentMultiplaneStart = 0x0037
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

// --- ETW ---

type GUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

// WNodeHeader — начало EVENT_TRACE_PROPERTIES.
type WNodeHeader struct {
	BufferSize        uint32
	ProviderId        uint32
	HistoricalContext uint64 // union: ULONG64 / { ULONG Version; ULONG Linkage; }
	TimeStamp         int64  // union: CountLost / KernelHandle / TimeStamp
	Guid              GUID
	ClientContext     uint32
	Flags             uint32
}

// EventTraceProperties — EVENT_TRACE_PROPERTIES с местом под имя сессии.
type EventTraceProperties struct {
	Wnode               WNodeHeader
	BufferSize          uint32
	MinimumBuffers      uint32
	MaximumBuffers      uint32
	MaximumFileSize     uint32
	LogFileMode         uint32
	FlushTimer          uint32
	EnableFlags         uint32
	AgeLimit            int32
	NumberOfBuffers     uint32
	FreeBuffers         uint32
	EventsLost          uint32
	BuffersWritten      uint32
	LogBuffersLost      uint32
	RealTimeBuffersLost uint32
	LoggerThreadId      uintptr
	LogFileNameOffset   uint32
	LoggerNameOffset    uint32
	LoggerName          [260]uint16
}

type EventDescriptor struct {
	Id      uint16
	Version uint8
	Channel uint8
	Level   uint8
	Opcode  uint8
	Task    uint16
	Keyword uint64
}

type EventHeader struct {
	Size            uint16
	HeaderType      uint16
	Flags           uint16
	EventProperty   uint16
	ThreadId        uint32
	ProcessId       uint32
	TimeStamp       int64
	ProviderId      GUID
	EventDescriptor EventDescriptor
	ProcessorTime   uint64
	ActivityId      GUID
}

type ETWBufferContext struct {
	ProcessorNumber uint8
	Alignment       uint8
	LoggerId        uint16
}

type EventRecord struct {
	EventHeader       EventHeader
	BufferContext     ETWBufferContext
	ExtendedDataCount uint16
	UserDataLength    uint16
	ExtendedData      uintptr
	UserData          uintptr
	UserContext       uintptr
}

type EventTraceHeader struct {
	Size          uint16
	HeaderType    uint8
	MarkerFlags   uint8
	Type          uint8
	Level         uint8
	Version       uint16
	ThreadId      uint32
	ProcessId     uint32
	TimeStamp     int64
	Guid          GUID
	ProcessorTime uint64
}

type EventTrace struct {
	Header           EventTraceHeader
	InstanceId       uint32
	ParentInstanceId uint32
	ParentGuid       GUID
	MofData          uintptr
	MofLength        uint32
	ClientContext    uint32
}

type SystemTime struct {
	Year         uint16
	Month        uint16
	DayOfWeek    uint16
	Day          uint16
	Hour         uint16
	Minute       uint16
	Second       uint16
	Milliseconds uint16
}

type TimeZoneInformation struct {
	Bias         int32
	StandardName [32]uint16
	StandardDate SystemTime
	StandardBias int32
	DaylightName [32]uint16
	DaylightDate SystemTime
	DaylightBias int32
}

type TraceLogfileHeader struct {
	BufferSize         uint32
	Version            uint32
	ProviderVersion    uint32
	NumberOfProcessors uint32
	EndTime            int64
	TimerResolution    uint32
	MaximumFileSize    uint32
	LogFileMode        uint32
	BuffersWritten     uint32
	LogInstanceGuid    GUID
	LoggerName         *uint16
	LogFileName        *uint16
	TimeZone           TimeZoneInformation
	BootTime           int64
	PerfFreq           int64
	StartTime          int64
	ReservedFlags      uint32
	BuffersLost        uint32
}

type EventTraceLogfileW struct {
	LogFileName         *uint16
	LoggerName          *uint16
	CurrentTime         int64
	BuffersRead         uint32
	ProcessTraceMode    uint32
	CurrentEvent        EventTrace
	LogfileHeader       TraceLogfileHeader
	BufferCallback      uintptr
	BufferSize          uint32
	Filled              uint32
	EventsLost          uint32
	EventRecordCallback uintptr
	IsKernelTrace       uint32
	Context             uintptr
}

// --- IP helper ---

// MIB_UDPROW_OWNER_PID: Windows не хранит remote-адрес для UDP-сокетов.
// Структура содержит только локальный адрес/порт и PID владельца.
type MIBUDPROWOWNERPID struct {
	LocalAddr uint32
	LocalPort uint32
	OwningPid uint32
}

type IPOptionInformation struct {
	Ttl         uint8
	Tos         uint8
	Flags       uint8
	OptionsSize uint8
	OptionsData uintptr
}

type ICMPEchoReply struct {
	Address       uint32
	Status        uint32
	RoundTripTime uint32
	DataSize      uint16
	Reserved      uint16
	Data          uintptr
	Options       IPOptionInformation
}
