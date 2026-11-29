//go:build windows

package metrics

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"bssvisuals/internal/winapi"
)

// Microsoft-Windows-DXGI.
var dxgiGUID = winapi.GUID{
	Data1: 0xCA11C036,
	Data2: 0x0102,
	Data3: 0x4A2D,
	Data4: [8]byte{0xA6, 0xAD, 0xF0, 0x3C, 0xFE, 0xD5, 0xD3, 0xC9},
}

const invalidTraceHandle = ^uint64(0)

// Активный сэмплер один: HUD в приложении один.
var activeFPS atomic.Pointer[fpsSampler]

type fpsSampler struct {
	pid uint32

	active atomic.Bool
	count  atomic.Uint64

	sessionName   string
	namePtr       *uint16
	props         *winapi.EventTraceProperties
	logfile       *winapi.EventTraceLogfileW
	sessionHandle uint64
	traceHandle   uint64

	started  bool
	stopOnce sync.Once
	done     chan struct{}
}

func newFPSSampler(pid uint32) *fpsSampler {
	return &fpsSampler{
		pid:  pid,
		done: make(chan struct{}),
	}
}

func (s *fpsSampler) setActive(v bool) {
	s.active.Store(v)
	if !v {
		s.count.Store(0)
	}
}

func (s *fpsSampler) reset() {
	s.count.Store(0)
}

func (s *fpsSampler) take() int {
	return int(s.count.Swap(0))
}

func (s *fpsSampler) start() error {
	s.sessionName = fmt.Sprintf("BssVisualsFPS-%d", os.Getpid())
	namePtr, err := syscall.UTF16PtrFromString(s.sessionName)
	if err != nil {
		return err
	}
	s.namePtr = namePtr

	props := &winapi.EventTraceProperties{}
	props.Wnode.BufferSize = uint32(unsafe.Sizeof(*props))
	props.Wnode.ClientContext = 1 // QPC
	props.Wnode.Flags = winapi.WNODE_FLAG_TRACED_GUID
	props.BufferSize = 64
	props.MinimumBuffers = 4
	props.MaximumBuffers = 64
	props.FlushTimer = 1
	props.LogFileMode = winapi.EVENT_TRACE_REAL_TIME_MODE
	props.LoggerNameOffset = uint32(unsafe.Offsetof(props.LoggerName))
	s.props = props

	// Убираем возможную сессию от прошлого запуска.
	s.stopSession()

	r, _, _ := winapi.StartTraceW.Call(
		uintptr(unsafe.Pointer(&s.sessionHandle)),
		uintptr(unsafe.Pointer(s.namePtr)),
		uintptr(unsafe.Pointer(s.props)),
	)
	if r == winapi.ERROR_ALREADY_EXISTS {
		s.stopSession()
		r, _, _ = winapi.StartTraceW.Call(
			uintptr(unsafe.Pointer(&s.sessionHandle)),
			uintptr(unsafe.Pointer(s.namePtr)),
			uintptr(unsafe.Pointer(s.props)),
		)
	}
	if r != 0 {
		s.stopSession()
		return etwError("StartTraceW", uint32(r))
	}

	r, _, _ = winapi.EnableTraceEx2.Call(
		uintptr(s.sessionHandle),
		uintptr(unsafe.Pointer(&dxgiGUID)),
		winapi.EVENT_CONTROL_CODE_ENABLE_PROVIDER,
		0, // level: win_LogAlways
		uintptr(winapi.DXGIKeyword),
		uintptr(winapi.DXGIKeyword),
		0, // timeout
		0, // enable parameters
	)
	if r != 0 {
		s.stopSession()
		return etwError("EnableTraceEx2", uint32(r))
	}

	s.logfile = &winapi.EventTraceLogfileW{
		LoggerName:          s.namePtr,
		ProcessTraceMode:    winapi.PROCESS_TRACE_MODE_REAL_TIME | winapi.PROCESS_TRACE_MODE_EVENT_RECORD,
		EventRecordCallback: eventRecordCallbackPtr,
	}

	r1, _, callErr := winapi.OpenTraceW.Call(uintptr(unsafe.Pointer(s.logfile)))
	s.traceHandle = uint64(r1)
	if s.traceHandle == 0 || s.traceHandle == invalidTraceHandle {
		s.stopSession()
		return fmt.Errorf("OpenTraceW: %v", callErr)
	}

	activeFPS.Store(s)
	s.started = true

	h := s.traceHandle
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		r, _, callErr := winapi.ProcessTrace.Call(uintptr(unsafe.Pointer(&h)), 1, 0, 0)
		if r != 0 {
			fmt.Printf("  [metrics] ProcessTrace: %v\n", callErr)
		}
		close(s.done)
	}()

	return nil
}

func (s *fpsSampler) stop() {
	s.stopOnce.Do(func() {
		s.active.Store(false)
		s.count.Store(0)
		activeFPS.CompareAndSwap(s, nil)

		s.stopSession()
		if s.traceHandle != 0 && s.traceHandle != invalidTraceHandle {
			winapi.CloseTrace.Call(uintptr(s.traceHandle))
			s.traceHandle = 0
		}
		if s.started {
			select {
			case <-s.done:
			case <-time.After(2 * time.Second):
			}
		}
	})
}

func (s *fpsSampler) stopSession() {
	// ControlTraceW умеет останавливать сессию по имени даже без валидного
	// handle. Это нужно, чтобы снять сессию, оставшуюся от прошлого запуска.
	if s.namePtr != nil && s.props != nil {
		winapi.ControlTraceW.Call(
			0,
			uintptr(unsafe.Pointer(s.namePtr)),
			uintptr(unsafe.Pointer(s.props)),
			winapi.EVENT_TRACE_CONTROL_STOP,
		)
	}
	s.sessionHandle = 0
}

func etwError(op string, code uint32) error {
	if code == winapi.ERROR_ACCESS_DENIED {
		return fmt.Errorf("%s: access denied (administrator required)", op)
	}
	return fmt.Errorf("%s: %v", op, syscall.Errno(code))
}

var eventRecordCallbackPtr = syscall.NewCallback(eventRecordCallback)

var seenEvents sync.Map

func eventRecordCallback(record *winapi.EventRecord) uintptr {
	s := activeFPS.Load()
	if s == nil || !s.active.Load() || record == nil {
		return 0
	}

	if debug {
		key := fmt.Sprintf("%08x/%d/%d", record.EventHeader.ProviderId.Data1, record.EventHeader.EventDescriptor.Id, record.EventHeader.ProcessId)
		if _, loaded := seenEvents.LoadOrStore(key, struct{}{}); !loaded {
			fmt.Printf("  [metrics] etw %s\n", key)
		}
	}

	if record.EventHeader.ProcessId != s.pid {
		return 0
	}

	switch record.EventHeader.EventDescriptor.Id {
	case winapi.DXGIPresentStart, winapi.DXGIPresentMultiplaneStart:
		s.count.Add(1)
	}
	return 0
}
