//go:build windows

package nativeui

import (
	"fmt"
	"image/color"
	"sync"

	"bssvisuals/internal/winapi"

	"gioui.org/app"
	"gioui.org/op"
	"gioui.org/op/paint"
)

// Window управляет единственным окном настроек Gio.
type Window struct {
	mu      sync.Mutex
	opening bool
	hwnd    uintptr
}

func (w *Window) Open() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.hwnd != 0 {
		if minimized, _, _ := winapi.IsIconic.Call(w.hwnd); minimized != 0 {
			winapi.ShowWindowAsync.Call(w.hwnd, winapi.SW_RESTORE)
		}
		if ok, _, _ := winapi.SetForegroundWindow.Call(w.hwnd); ok == 0 {
			winapi.FlashTaskbar(w.hwnd, true)
		}
		return
	}
	if w.opening {
		return
	}
	w.opening = true
	go w.run()
}

func (w *Window) run() {
	defer func() {
		w.mu.Lock()
		w.hwnd = 0
		w.opening = false
		w.mu.Unlock()
	}()
	window := new(app.Window)
	window.Option(app.Title("BSS Visuals · Native UI (Beta)"), app.Size(1000, 650))
	var ops op.Ops
	for {
		switch event := window.Event().(type) {
		case app.Win32ViewEvent:
			w.mu.Lock()
			w.hwnd = event.HWND
			w.mu.Unlock()
		case app.FrameEvent:
			ops.Reset()
			paint.Fill(&ops, color.NRGBA{R: 18, G: 19, B: 21, A: 255})
			event.Frame(&ops)
		case app.DestroyEvent:
			if event.Err != nil {
				fmt.Printf("  [nativeui] %v\n", event.Err)
			}
			return
		}
	}
}
