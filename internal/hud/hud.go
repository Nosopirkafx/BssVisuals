//go:build windows

package hud

import (
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"

	"bssvisuals/internal/appearance"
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
	WindowUpdates <-chan struct{}
	// Sticker — выбранный на сеанс стикер. Пустое значение даёт текстовую плашку.
	Sticker string
	// Watermark отдаёт настройки плашки на текущий запуск.
	Watermark         func() appearance.Watermark
	PrecisionReminder func() bool
	// OnReady вызывается после первого показа ватермарки.
	OnReady func()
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

	html, err := buildHTML(opts.Sticker)
	if err != nil {
		fmt.Println("  [hud] assets unavailable")
		return
	}

	// WebView2 создаёт видимое окно до возврата NewWithOptions.
	// Прячем его отдельным потоком, чтобы не было белого всплеска.
	title := fmt.Sprintf("BSS Visuals HUD (%d)", os.Getpid())
	stopHide, hideDone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(hideDone)
		hideWhileLoading(title, stopHide)
	}()

	w := webview2.NewWithOptions(webview2.WebViewOptions{
		WindowOptions: webview2.WindowOptions{
			Title:  title,
			Width:  1,
			Height: 1,
		},
		Debug: opts.Debug,
	})
	close(stopHide)
	<-hideDone

	if w == nil {
		fmt.Println("  [hud] webview2 unavailable")
		return
	}

	hwnd := uintptr(w.Window())

	// Уводим свой HWND за экран даже если создание завершилось раньше опроса.
	moveOffscreen(hwnd)
	styleWindow(hwnd)
	dwmCorners := winapi.RoundSmallCorners(hwnd)
	glow := newGlowWindow()
	if glow.hwnd != 0 {
		defer winapi.DestroyWindow.Call(glow.hwnd)
	}

	st := &sizeState{}
	ready := make(chan struct{})
	sizeUpdates := make(chan struct{}, 1)
	var readyOnce sync.Once

	if err := w.Bind("hudSize", func(width, height int) {
		if width <= 0 || height <= 0 {
			return
		}
		ww, hh := int32(width), int32(height)
		st.set(ww, hh)
		if !dwmCorners {
			applyRegion(hwnd, ww, hh)
		}
		readyOnce.Do(func() { close(ready) })
		select {
		case sizeUpdates <- struct{}{}:
		default:
		}
	}); err != nil {
		return
	}

	// NavigateToString ограничен 2 МБ. Встроенные шрифты загружаем
	// вместе со страницей из временного локального файла.
	page, err := os.CreateTemp("", "bssvisuals-hud-*.html")
	if err != nil {
		fmt.Println("  [hud] page unavailable")
		w.Destroy()
		return
	}
	defer os.Remove(page.Name())
	_, writeErr := page.WriteString(html)
	closeErr := page.Close()
	if writeErr != nil || closeErr != nil {
		fmt.Println("  [hud] page unavailable")
		w.Destroy()
		return
	}
	address := url.URL{Scheme: "file", Path: "/" + filepath.ToSlash(page.Name())}
	w.Navigate(address.String())

	stop := make(chan struct{})
	if opts.Target != 0 && opts.Watermark != nil {
		go updateWebsitePing(opts.Target, ready, stop, w, opts.Watermark)
	}
	trackDone := make(chan struct{})
	go func() {
		defer close(trackDone)
		track(opts, hwnd, st, ready, stop, sizeUpdates, w, &glow)
	}()

	// Создание WebView2 забирает фокус — возвращаем его игре.
	if opts.Target != 0 {
		roblox.Focus(opts.Target)
	}

	if opts.Duration > 0 {
		time.AfterFunc(opts.Duration, func() { w.Destroy() })
	}

	w.Run()
	close(stop)
	<-trackDone
}

// hideWhileLoading ищет только что созданное окно WebView2 и уводит его
// за пределы экрана. Скрывать нельзя: WebView2 перестаёт отрисовывать страницу.
func hideWhileLoading(title string, stop <-chan struct{}) {
	windowTitle, _ := syscall.UTF16PtrFromString(title)
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			hwnd, _, _ := winapi.FindWindowW.Call(0, uintptr(unsafe.Pointer(windowTitle)))
			if hwnd != 0 {
				moveOffscreen(hwnd)
				return
			}
		}
	}
}

func moveOffscreen(hwnd uintptr) {
	offscreen := int32(-32000)
	winapi.SetWindowPos.Call(hwnd, 0, uintptr(offscreen), uintptr(offscreen), 0, 0,
		winapi.SWP_NOSIZE|winapi.SWP_NOZORDER|winapi.SWP_NOACTIVATE)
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
	rgn, _, _ := winapi.CreateRoundRectRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), 16, 16)
	if rgn != 0 {
		if ok, _, _ := winapi.SetWindowRgn.Call(hwnd, rgn, 1); ok == 0 {
			winapi.DeleteObject.Call(rgn)
		}
	}
}

// track размещает HUD по центру клиента и скрывает его вместе с игрой.
func track(opts Options, hwnd uintptr, st *sizeState, ready, stop, sizeUpdates <-chan struct{}, view webview2.WebView, glow *glowWindow) {
	select {
	case <-ready:
	case <-stop:
		return
	}

	ticker := time.NewTicker(roblox.WindowCheckInterval)
	defer ticker.Stop()
	var last roblox.Rect
	var lastClick time.Time
	shown := false
	var lastAppearance appearance.Watermark
	var lastReminder bool

	for {
		settings := appearance.Watermark{Visible: true, Text: appearance.WatermarkText, Top: opts.Top, Scale: 100, Font: appearance.FontInter,
			Blocks: appearance.DefaultBlocks(), Sticker: opts.Sticker}
		if opts.Watermark != nil {
			settings = opts.Watermark()
		}
		if settings.Text != lastAppearance.Text || settings.Font != lastAppearance.Font || settings.Accent != lastAppearance.Accent ||
			settings.Scale != lastAppearance.Scale || settings.Glow != lastAppearance.Glow || settings.Sticker != lastAppearance.Sticker || !slices.Equal(settings.Blocks, lastAppearance.Blocks) {
			payload, _ := json.Marshal(settings)
			js := "window.setWatermarkAppearance(" + string(payload) + ")"
			view.Dispatch(func() { view.Eval(js) })
			lastAppearance = settings
		}
		reminder := settings.Precision && opts.PrecisionReminder != nil && opts.PrecisionReminder()
		if reminder != lastReminder {
			js := fmt.Sprintf("window.setPrecisionReminder(%t)", reminder)
			view.Dispatch(func() { view.Eval(js) })
			lastReminder = reminder
		}
		w, h := st.size()
		next := roblox.Rect{W: w, H: h, Y: settings.Top}
		visible := w > 0 && h > 0 && settings.Visible && (reminder || len(settings.Blocks) > 1 ||
			(len(settings.Blocks) == 1 && (settings.Blocks[0] != "image" || settings.Sticker != "")))
		if opts.Target != 0 {
			if visible && alive(opts.Target) && isForeground(opts.Target) {
				r, ok := roblox.ClientRect(opts.Target)
				visible = ok && r.W > 0 && r.H > 0
				next.X = r.X + (r.W-w)/2
				if settings.Bottom {
					// На клиенте 1920×1080 пассивки начинаются примерно в 140 px от низа.
					const hotbarClearance = 150
					next.Y = max(0, r.H-h-hotbarClearance)
				}
				next.Y += r.Y
			} else {
				visible = false
			}
		} else {
			sw, _, _ := winapi.GetSystemMetrics.Call(winapi.SM_CXSCREEN)
			next.X = (int32(sw) - w) / 2
		}

		if visible {
			if !shown || next != last {
				flags := uintptr(winapi.SWP_NOACTIVATE | winapi.SWP_SHOWWINDOW)
				if shown && next.W == last.W && next.H == last.H {
					flags |= winapi.SWP_NOSIZE
				}
				winapi.SetWindowPos.Call(hwnd, winapi.HWND_TOPMOST,
					uintptr(next.X), uintptr(next.Y), uintptr(next.W), uintptr(next.H), flags)
				last = next
			}
			if !shown || time.Since(lastClick) >= 500*time.Millisecond {
				makeClickThrough(hwnd)
				lastClick = time.Now()
			}
			shown = true
			if opts.OnReady != nil {
				opts.OnReady()
				opts.OnReady = nil
			}
		} else if shown {
			winapi.ShowWindow.Call(hwnd, winapi.SW_HIDE)
			shown = false
		}

		glow.update(hwnd, next, visible && settings.Glow, appearance.AccentRGB(settings.Accent))

		select {
		case <-stop:
			return
		case <-opts.WindowUpdates:
		case <-sizeUpdates:
		case <-ticker.C:
		}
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

// Logo возвращает стикер Photon Bee для шапки настроек.
func Logo() []byte {
	data, _ := assets.ReadFile("stickers/Hivesticker_flying_photon_bee.webp")
	return data
}

// Stickers возвращает встроенные изображения для библиотеки настроек.
func Stickers() map[string]string {
	result := make(map[string]string)
	for name, file := range map[string]string{
		"Photon Bee":         "Hivesticker_flying_photon_bee.webp",
		"Honey Bee Bear":     "Hivesticker_honey_bee_bear.webp",
		"Festive Pufferfish": "Hivesticker_festive_pufferfish.webp",
	} {
		if data, err := assets.ReadFile("stickers/" + file); err == nil {
			result[name] = "data:image/webp;base64," + base64.StdEncoding.EncodeToString(data)
		}
	}
	return result
}

// RandomSticker выбирает стикер для HUD и его предпросмотра.
func RandomSticker() string {
	entries, err := assets.ReadDir("stickers")
	if err != nil {
		return ""
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	if len(names) == 0 {
		return ""
	}

	name := names[rand.Intn(len(names))]
	data, err := assets.ReadFile("stickers/" + name)
	if err != nil {
		return ""
	}

	return "data:image/webp;base64," + base64.StdEncoding.EncodeToString(data)
}

func buildHTML(sticker string) (string, error) {
	tmpl, err := assets.ReadFile("hud.html")
	if err != nil {
		return "", err
	}

	image := ""
	if sticker != "" {
		image = `<img src="` + sticker + `" alt="">`
	}
	return strings.NewReplacer(
		"{{STICKER}}", image,
		"{{RENDERER}}", appearance.BlockRenderer,
		"{{WATERMARK_CSS}}", appearance.WatermarkCSS,
		"{{INTER}}", base64.StdEncoding.EncodeToString(appearance.Inter),
		"{{FONTS}}", appearance.FontCSS(true),
	).Replace(string(tmpl)), nil
}
