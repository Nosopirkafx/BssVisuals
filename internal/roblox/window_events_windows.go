//go:build windows

package roblox

import (
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"bssvisuals/internal/winapi"
)

// WindowCheckInterval — запасная проверка на случай пропущенного уведомления.
const WindowCheckInterval = 250 * time.Millisecond

type watcher struct {
	target  uintptr
	updates []chan<- struct{}
}

var watchers sync.Map
var windowEventCallback = syscall.NewCallback(func(hook uintptr, event uint32, hwnd uintptr, object, child int32, _, _ uint32) uintptr {
	value, ok := watchers.Load(hook)
	if !ok {
		return 0
	}
	w := value.(watcher)
	if event != winapi.EVENT_SYSTEM_FOREGROUND && (hwnd != w.target || object != 0 || child != 0) {
		return 0
	}
	for _, update := range w.updates {
		select {
		case update <- struct{}{}:
		default:
		}
	}
	return 0
})

// WatchWindow посылает каждому получателю сигнал перечитать положение окна.
// Каналы должны иметь буфер: несколько событий объединяются в один сигнал.
func WatchWindow(target uintptr, updates ...chan<- struct{}) func() {
	thread := make(chan uintptr, 1)
	done := make(chan struct{})
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		defer close(done)

		var msg winapi.MSG
		// Создаём очередь до публикации ID потока для PostThreadMessageW.
		winapi.PeekMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0, 0)
		id, _, _ := winapi.GetCurrentThreadId.Call()

		pid := uintptr(PID(target))
		for _, subscription := range [...]struct{ first, last, pid uintptr }{
			{winapi.EVENT_SYSTEM_FOREGROUND, winapi.EVENT_SYSTEM_FOREGROUND, 0},
			{winapi.EVENT_SYSTEM_MINIMIZESTART, winapi.EVENT_SYSTEM_MINIMIZEEND, pid},
			{winapi.EVENT_OBJECT_LOCATIONCHANGE, winapi.EVENT_OBJECT_LOCATIONCHANGE, pid},
		} {
			handle, _, _ := winapi.SetWinEventHook.Call(subscription.first, subscription.last,
				0, windowEventCallback, subscription.pid, 0, winapi.WINEVENT_OUTOFCONTEXT)
			if handle != 0 {
				watchers.Store(handle, watcher{target, updates})
				defer watchers.Delete(handle)
				defer winapi.UnhookWinEvent.Call(handle)
			}
		}

		thread <- id
		for {
			result, _, _ := winapi.GetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
			if int32(result) <= 0 {
				return
			}
			winapi.TranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			winapi.DispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}()

	id := <-thread
	return func() {
		if posted, _, _ := winapi.PostThreadMessageW.Call(id, winapi.WM_QUIT, 0, 0); posted != 0 {
			<-done
		}
	}
}
