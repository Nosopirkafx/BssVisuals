//go:build windows

package nativeui

import (
	"fmt"
	"sync"

	"bssvisuals/internal/overlay"
	"bssvisuals/internal/winapi"

	"gioui.org/app"
	"gioui.org/io/system"
	"gioui.org/op"
)

// Window управляет окном настроек Gio и панелью отладки интерфейса.
type Window struct {
	mu         sync.Mutex
	main       *app.Window
	tester     *app.Window
	hwnd       uintptr
	testerHWND uintptr
	paired     bool
	logo       []byte
	choice     fontChoice
	motion     motionChoice
	overview   OverviewInfo
	watermark  WatermarkConnection
}

func NewWindow(logo []byte, overview OverviewInfo, watermark WatermarkConnection) *Window {
	return &Window{logo: logo, choice: defaultFontChoice(), motion: defaultMotionChoice(), overview: overview, watermark: watermark}
}

func (w *Window) Open() {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.main == nil {
		w.main = new(app.Window)
		w.paired = false
		go w.run(w.main)
	} else if w.hwnd != 0 {
		raiseWindow(w.hwnd)
	}
	if w.tester == nil {
		w.tester = new(app.Window)
		w.paired = false
		go w.runTester(w.tester)
	} else if w.testerHWND != 0 {
		raiseWindow(w.testerHWND)
	}
}

func raiseWindow(hwnd uintptr) {
	if minimized, _, _ := winapi.IsIconic.Call(hwnd); minimized != 0 {
		winapi.ShowWindowAsync.Call(hwnd, winapi.SW_RESTORE)
	}
	if ok, _, _ := winapi.SetForegroundWindow.Call(hwnd); ok == 0 {
		winapi.FlashTaskbar(hwnd, true)
	}
}

func (w *Window) run(window *app.Window) {
	defer func() {
		w.mu.Lock()
		w.hwnd = 0
		w.main = nil
		tester := w.tester
		w.mu.Unlock()
		if tester != nil {
			tester.Invalidate()
		}
	}()
	window.Option(app.Title("BSS Visuals · Native UI (Beta)"), app.Size(1040, 620),
		app.MinSize(nativeMinWidth, 480), app.Decorated(false))
	ui := newShell(w.logo)
	ui.startOpening = true
	ui.overviewUI.info = w.overview
	ui.watermarkUI.connection = w.watermark
	ui.buffUI.setIcons(overlay.BuffIcons())
	ui.watermarkUI.invalidate = window.Invalidate
	ui.watermarkUI.chooseFile = func() (string, error) {
		w.mu.Lock()
		hwnd := w.hwnd
		w.mu.Unlock()
		return winapi.ChooseImageFile(hwnd)
	}
	var ops op.Ops
	for {
		switch event := window.Event().(type) {
		case app.Win32ViewEvent:
			w.mu.Lock()
			w.hwnd = event.HWND
			w.placePair()
			w.mu.Unlock()
		case app.FrameEvent:
			gtx := app.NewContext(&ops, event)
			w.mu.Lock()
			choice := w.choice
			motion := w.motion
			w.mu.Unlock()
			ui.setFont(choice)
			ui.motion = motion
			action := ui.update(gtx)
			ui.layout(gtx)
			event.Frame(&ops)
			if action != 0 {
				window.Perform(action)
			}
		case app.DestroyEvent:
			if event.Err != nil {
				fmt.Printf("  [nativeui] %v\n", event.Err)
			}
			if w.overview.Exit != nil {
				w.overview.Exit()
			}
			return
		}
	}
}

func (w *Window) placePair() {
	if !w.paired && w.hwnd != 0 && w.testerHWND != 0 {
		w.paired = true
		winapi.PlaceWindowPair(w.hwnd, w.testerHWND)
	}
}

func (w *Window) runTester(window *app.Window) {
	defer func() {
		w.mu.Lock()
		w.testerHWND = 0
		w.tester = nil
		w.mu.Unlock()
	}()
	window.Option(app.Title("BSS Visuals · Debug Panel"), app.Size(380, 780), app.MinSize(340, 400))
	w.mu.Lock()
	debug := newDebugPanel(w.choice, w.motion)
	w.mu.Unlock()
	var ops op.Ops
	for {
		switch event := window.Event().(type) {
		case app.Win32ViewEvent:
			w.mu.Lock()
			w.testerHWND = event.HWND
			w.placePair()
			w.mu.Unlock()
		case app.FrameEvent:
			gtx := app.NewContext(&ops, event)
			choice, motion := debug.layout(gtx)
			event.Frame(&ops)
			w.mu.Lock()
			changed := choice != w.choice || motion != w.motion
			w.choice = choice
			w.motion = motion
			main := w.main
			w.mu.Unlock()
			if changed && main != nil {
				main.Invalidate()
			}
		case app.DestroyEvent:
			if event.Err != nil {
				fmt.Printf("  [nativeui debug] %v\n", event.Err)
			}
			return
		}
		w.mu.Lock()
		mainClosed := w.main == nil
		w.mu.Unlock()
		if mainClosed {
			window.Perform(system.ActionClose)
		}
	}
}
