//go:build windows

package hud

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"

	"bssvisuals/internal/metrics"
	"bssvisuals/internal/roblox"
	"bssvisuals/internal/winapi"
)

//go:embed hud.html stickers/*.webp
var assets embed.FS

var (
	ole32          = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx = ole32.NewProc("CoInitializeEx")
	coUninitialize = ole32.NewProc("CoUninitialize")
)

// Options задаёт цель и положение HUD.
type Options struct {
	// Target — окно Roblox. 0 означает демо-режим (первичный экран).
	Target uintptr
	// Top — отступ от верхней границы клиентской области (или экрана в демо).
	Top int32
	// Duration — авто-закрытие для демо. 0 — работать до выхода процесса.
	Duration time.Duration
	// Debug включает devtools и контекстное меню WebView2.
	Debug bool
}

type sizeState struct {
	mu   sync.Mutex
	w, h int32
}

func (s *sizeState) set(w, h int32) {
	s.mu.Lock()
	s.w, s.h = w, h
	s.mu.Unlock()
}

func (s *sizeState) size() (int32, int32) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.w, s.h
}

// Run создаёт окно HUD и блокируется в цикле сообщений WebView2.
// Вызывать из отдельной горутины: внутри поток закрепляется под COM STA.
func Run(opts Options) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// WebView2 требует инициализированный COM-апартамент на UI-потоке.
	coInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
	defer coUninitialize.Call()

	html, err := buildHTML()
	if err != nil {
		fmt.Println("  [hud] assets unavailable")
		return
	}

	// WebView2 создаёт видимое окно до возврата NewWithOptions.
	// Прячем его отдельным потоком, чтобы не было белого всплеска.
	stopHide := make(chan struct{})
	go hideWhileLoading(stopHide)

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		WindowOptions: webview2.WindowOptions{
			Title:  "BSS Visuals HUD",
			Width:  1,
			Height: 1,
		},
		Debug: opts.Debug,
	})
	close(stopHide)

	if w == nil {
		fmt.Println("  [hud] webview2 unavailable")
		return
	}

	hwnd := uintptr(w.Window())

	// Окно уже уведено за экран в hideWhileLoading; оставляем его visible,
	// чтобы WebView2 успел отрисовать страницу.
	styleWindow(hwnd)

	st := &sizeState{}
	ready := make(chan struct{})
	var readyOnce sync.Once

	var svc *metrics.Service
	if opts.Target != 0 {
		svc = metrics.New(opts.Target)
		svc.Start()
		defer svc.Stop()
	}

	if err := w.Bind("hudSize", func(width, height int) {
		if width <= 0 || height <= 0 {
			return
		}
		ww, hh := int32(width), int32(height)
		st.set(ww, hh)
		applyRegion(hwnd, ww, hh)
		readyOnce.Do(func() { close(ready) })
	}); err != nil {
		return
	}

	w.SetHtml(html)

	stop := make(chan struct{})
	go track(opts, hwnd, st, ready, stop, svc)

	if svc != nil {
		go func() {
			select {
			case <-ready:
			case <-stop:
				return
			}
			for {
				var snap metrics.Snapshot
				var ok bool
				select {
				case <-stop:
					return
				case snap, ok = <-svc.Updates():
					if !ok {
						return
					}
				}
				payload := struct {
					Ping string `json:"ping"`
					FPS  string `json:"fps"`
				}{
					Ping: metrics.FormatPing(snap),
					FPS:  metrics.FormatFPS(snap),
				}
				data, err := json.Marshal(payload)
				if err != nil {
					continue
				}
				js := "window.setMetrics(" + string(data) + ")"
				w.Dispatch(func() {
					w.Eval(js)
				})
			}
		}()
	}

	// Создание WebView2 забирает фокус — возвращаем его игре.
	if opts.Target != 0 {
		roblox.Focus(opts.Target)
	}

	if opts.Duration > 0 {
		time.AfterFunc(opts.Duration, func() { w.Destroy() })
	}

	w.Run()
	close(stop)
}

const hudWindowTitle = "BSS Visuals HUD"

// hideWhileLoading ищет только что созданное окно WebView2 и уводит его
// за пределы экрана. Скрывать нельзя: WebView2 перестаёт отрисовывать страницу.
func hideWhileLoading(stop <-chan struct{}) {
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			title, _ := syscall.UTF16PtrFromString(hudWindowTitle)
			hwnd, _, _ := winapi.FindWindowW.Call(0, uintptr(unsafe.Pointer(title)))
			if hwnd != 0 {
				offscreen := int32(-32000)
				winapi.SetWindowPos.Call(hwnd, 0,
					uintptr(offscreen), uintptr(offscreen), 0, 0,
					uintptr(winapi.SWP_NOSIZE|winapi.SWP_NOZORDER|winapi.SWP_NOACTIVATE))
				return
			}
		}
	}
}

// styleWindow превращает обычное окно WebView2 в маленький topmost-попап.
func styleWindow(hwnd uintptr) {
	const gwlStyle = winapi.GWL_STYLE
	const gwlExStyle = winapi.GWL_EXSTYLE

	style, _, _ := winapi.GetWindowLong.Call(hwnd, gwlStyle)
	style &^= uintptr(winapi.WS_CAPTION | winapi.WS_THICKFRAME |
		winapi.WS_MINIMIZEBOX | winapi.WS_MAXIMIZEBOX | winapi.WS_SYSMENU)
	style |= uintptr(winapi.WS_POPUP)
	winapi.SetWindowLong.Call(hwnd, gwlStyle, style)

	ex, _, _ := winapi.GetWindowLong.Call(hwnd, gwlExStyle)
	ex |= uintptr(winapi.WS_EX_TOPMOST | winapi.WS_EX_TOOLWINDOW |
		winapi.WS_EX_NOACTIVATE | winapi.WS_EX_TRANSPARENT)
	winapi.SetWindowLong.Call(hwnd, gwlExStyle, ex)

	winapi.SetWindowPos.Call(hwnd, winapi.HWND_TOPMOST, 0, 0, 0, 0,
		uintptr(winapi.SWP_FRAMECHANGED|winapi.SWP_NOMOVE|winapi.SWP_NOSIZE|
			winapi.SWP_NOZORDER|winapi.SWP_NOACTIVATE))
}

// applyRegion вырезает скруглённый прямоугольник, повторяющий border-radius 6px.
func applyRegion(hwnd uintptr, w, h int32) {
	rgn, _, _ := winapi.CreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), 12, 12)
	if rgn != 0 {
		winapi.SetWindowRgn.Call(hwnd, rgn, 1)
	}
}

// track держит HUD по центру под верхними шкалами и скрывает его вместе с игрой.
func track(opts Options, hwnd uintptr, st *sizeState, ready <-chan struct{}, stop <-chan struct{}, svc *metrics.Service) {
	select {
	case <-ready:
	case <-stop:
		return
	}

	shown := false
	var lastClick time.Time

	for {
		select {
		case <-stop:
			return
		default:
		}

		w, h := st.size()
		if w <= 0 || h <= 0 {
			if svc != nil {
				svc.SetActive(false)
			}
			time.Sleep(50 * time.Millisecond)
			continue
		}

		var x, y int32
		active := false

		if opts.Target != 0 {
			if !alive(opts.Target) || !isForeground(opts.Target) {
				if shown {
					winapi.ShowWindow.Call(hwnd, winapi.SW_HIDE)
					shown = false
				}
				if svc != nil {
					svc.SetActive(false)
				}
				time.Sleep(100 * time.Millisecond)
				continue
			}

			r, ok := roblox.ClientRect(opts.Target)
			if !ok || r.W <= 0 || r.H <= 0 {
				if shown {
					winapi.ShowWindow.Call(hwnd, winapi.SW_HIDE)
					shown = false
				}
				if svc != nil {
					svc.SetActive(false)
				}
				time.Sleep(50 * time.Millisecond)
				continue
			}
			x = r.X + (r.W-w)/2
			y = r.Y + opts.Top
			active = true
		} else {
			sw, _, _ := winapi.GetSystemMetrics.Call(winapi.SM_CXSCREEN)
			x = (int32(sw) - w) / 2
			y = opts.Top
		}

		if svc != nil {
			svc.SetActive(active)
		}

		winapi.SetWindowPos.Call(hwnd, winapi.HWND_TOPMOST,
			uintptr(x), uintptr(y), uintptr(w), uintptr(h),
			uintptr(winapi.SWP_NOACTIVATE|winapi.SWP_SHOWWINDOW))

		if !shown {
			winapi.ShowWindow.Call(hwnd, winapi.SW_SHOWNOACTIVATE)
			shown = true
		}

		// Дочерние окна Chromium создаются после навигации — обновляем стили.
		if time.Since(lastClick) > 500*time.Millisecond {
			makeClickThrough(hwnd)
			lastClick = time.Now()
		}

		time.Sleep(50 * time.Millisecond)
	}
}

var clickThroughProc = syscall.NewCallback(func(child uintptr, _ uintptr) uintptr {
	const gwlExStyle = winapi.GWL_EXSTYLE
	ex, _, _ := winapi.GetWindowLong.Call(child, gwlExStyle)
	winapi.SetWindowLong.Call(child, gwlExStyle,
		ex|uintptr(winapi.WS_EX_TRANSPARENT|winapi.WS_EX_NOACTIVATE))
	return 1
})

func makeClickThrough(hwnd uintptr) {
	const gwlExStyle = winapi.GWL_EXSTYLE
	ex, _, _ := winapi.GetWindowLong.Call(hwnd, gwlExStyle)
	winapi.SetWindowLong.Call(hwnd, gwlExStyle,
		ex|uintptr(winapi.WS_EX_TRANSPARENT|winapi.WS_EX_NOACTIVATE))
	winapi.EnumChildWindows.Call(hwnd, clickThroughProc, 0)
}

func alive(hwnd uintptr) bool {
	if v, _, _ := winapi.IsWindow.Call(hwnd); v == 0 {
		return false
	}
	if v, _, _ := winapi.IsWindowVisible.Call(hwnd); v == 0 {
		return false
	}
	if v, _, _ := winapi.IsIconic.Call(hwnd); v != 0 {
		return false
	}
	return true
}

// isForeground проверяет, что Roblox или его дочернее окно сейчас активны.
// При Alt+Tab, Win+D и переходе в другое приложение HUD скрывается.
func isForeground(hwnd uintptr) bool {
	fg, _, _ := winapi.GetForegroundWindow.Call()
	if fg == hwnd {
		return true
	}
	if fg == 0 {
		return false
	}
	root, _, _ := winapi.GetAncestor.Call(fg, winapi.GA_ROOT)
	return root == hwnd
}

func buildHTML() (string, error) {
	entries, err := assets.ReadDir("stickers")
	if err != nil {
		return "", err
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	if len(names) == 0 {
		return "", fmt.Errorf("no stickers")
	}

	name := names[rand.Intn(len(names))]
	data, err := assets.ReadFile("stickers/" + name)
	if err != nil {
		return "", err
	}

	src := "data:image/webp;base64," + base64.StdEncoding.EncodeToString(data)

	tmpl, err := assets.ReadFile("hud.html")
	if err != nil {
		return "", err
	}

	return strings.ReplaceAll(string(tmpl), "{{STICKER}}", src), nil
}
