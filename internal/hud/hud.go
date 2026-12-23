//go:build windows

package hud

import (
	"bytes"
	"embed"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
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

//go:embed hud.html buffs.css buffs.js stickers/*.webp
var assets embed.FS

var (
	ole32          = syscall.NewLazyDLL("ole32.dll")
	coInitializeEx = ole32.NewProc("CoInitializeEx")
	coUninitialize = ole32.NewProc("CoUninitialize")
)

// Options задаёт цель и положение HUD.
type Options struct {
	WindowUpdates <-chan struct{}
	Buffs         *BuffSource
	Stop          <-chan struct{}
	// Sticker — выбранный на сеанс стикер. Пустое значение даёт текстовую плашку.
	Sticker string
	// Watermark отдаёт настройки плашки на текущий запуск.
	Watermark func() appearance.Watermark
	// OnReady вызывается после первого кадра WebView2, даже вне фокуса Roblox.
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

type frameState struct {
	mu    sync.Mutex
	image image.Image
}

func (s *frameState) set(img image.Image) {
	s.mu.Lock()
	s.image = img
	s.mu.Unlock()
}

func (s *frameState) current() image.Image {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.image
}

// Run создаёт окно HUD и блокируется в цикле сообщений WebView2.
// Вызывать из отдельной горутины: внутри поток закрепляется под COM STA.
func Run(opts Options) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	// WebView2 требует инициализированный COM-апартамент на UI-потоке.
	coInitializeEx.Call(0, 2) // COINIT_APARTMENTTHREADED
	defer coUninitialize.Call()

	html, err := buildHTML(opts.Sticker, opts.Buffs)
	if err != nil {
		fmt.Println("  [hud] assets unavailable")
		return
	}

	// WebView2 создаёт видимое окно до возврата NewWithOptions.
	// Прячем его отдельным потоком, чтобы не было белого всплеска.
	foreground, _, _ := winapi.GetForegroundWindow.Call()
	title := fmt.Sprintf("BSS Visuals HUD (%d)", os.Getpid())
	stopHide, hideDone := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(hideDone)
		hideWhileLoading(title, stopHide)
	}()

	w := openWebView(webview2.WebViewOptions{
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

	// HTML рассчитывает макет и рисует кадры за экраном. Игру покрывает
	// отдельное layered-окно, независимое от оконного композитора WebView2.
	moveOffscreen(uintptr(w.Window()))
	hwnd := newLayerWindow("BSS Visuals Watermark")
	if hwnd == 0 {
		fmt.Println("  [hud] native window unavailable")
		w.Destroy()
		return
	}
	defer winapi.DestroyWindow.Call(hwnd)
	glow := glowWindow{hwnd: newLayerWindow("BSS Visuals Glow")}
	if glow.hwnd != 0 {
		defer winapi.DestroyWindow.Call(glow.hwnd)
	}

	st := &frameState{}
	ready := make(chan struct{})
	frameUpdates := make(chan struct{}, 1)
	var buffs *buffLayer
	if opts.Buffs != nil {
		buffWindow := newLayerWindow("BSS Visuals Buff Panel")
		if buffWindow != 0 {
			defer winapi.DestroyWindow.Call(buffWindow)
			buffs = &buffLayer{hwnd: buffWindow, source: opts.Buffs}
			if err := w.Bind("buffFrame", func(version int, encoded string) {
				if buffs.receive(version, encoded) {
					opts.Buffs.notify()
				}
			}); err == nil {
				if err = w.Bind("buffReady", func() { opts.Buffs.ready.Store(true); opts.Buffs.notify() }); err != nil {
					fmt.Printf("  [hud] buff panel readiness unavailable: %v\n", err)
				}
			} else {
				fmt.Printf("  [hud] buff panel frame binding unavailable: %v\n", err)
			}
			defer opts.Buffs.ready.Store(false)
		}
	}
	var readyOnce sync.Once
	if err := w.Bind("hudFrame", func(encoded string) {
		if len(encoded) > 512<<10 {
			return
		}
		raw, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(raw))
		if err != nil || cfg.Width < 1 || cfg.Width > 2048 || cfg.Height < 1 || cfg.Height > 160 {
			return
		}
		img, err := png.Decode(bytes.NewReader(raw))
		if err != nil {
			return
		}
		st.set(img)
		readyOnce.Do(func() {
			close(ready)
			if opts.OnReady != nil {
				opts.OnReady()
			}
		})
		select {
		case frameUpdates <- struct{}{}:
		default:
		}
	}); err != nil {
		fmt.Println("  [hud] frame binding unavailable")
		w.Destroy()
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
	trackDone := make(chan struct{})
	go func() {
		defer close(trackDone)
		track(opts, hwnd, st, ready, stop, frameUpdates, w, &glow, buffs)
	}()

	// Сохраняем фокус интерфейса при подключении через Roblox Sync.
	if foreground != 0 {
		winapi.SetForegroundWindow.Call(foreground)
	}
	if opts.Stop != nil {
		go func() {
			select {
			case <-opts.Stop:
				w.Destroy()
			case <-stop:
			}
		}()
	}

	if opts.Duration > 0 {
		time.AfterFunc(opts.Duration, func() { w.Destroy() })
	}

	w.Run()
	close(stop)
	<-trackDone
}

func openWebView(options webview2.WebViewOptions) (view webview2.WebView) {
	// Ошибка создания контроллера в библиотеке WebView2 может прийти как panic.
	// В этом случае возвращаемся в интерфейс настроек, чтобы пользователь мог повторить Sync.
	defer func() {
		if failure := recover(); failure != nil {
			fmt.Printf("  [hud] webview2 initialization failed: %v\n", failure)
			view = nil
		}
	}()
	return webview2.NewWithOptions(options)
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
	ex, _, _ := winapi.GetWindowLong.Call(hwnd, winapi.GWL_EXSTYLE)
	winapi.SetWindowLong.Call(hwnd, winapi.GWL_EXSTYLE, ex|winapi.WS_EX_TOOLWINDOW|winapi.WS_EX_NOACTIVATE)
	offscreen := int32(-32000)
	winapi.SetWindowPos.Call(hwnd, 0, uintptr(offscreen), uintptr(offscreen), 0, 0,
		winapi.SWP_NOSIZE|winapi.SWP_NOZORDER|winapi.SWP_NOACTIVATE)
}

// track размещает HUD по центру клиента и скрывает его вместе с игрой.
func track(opts Options, hwnd uintptr, st *frameState, ready, stop, frameUpdates <-chan struct{}, view webview2.WebView, glow *glowWindow, buffs *buffLayer) {
	select {
	case <-ready:
	case <-opts.Stop:
		return
	case <-stop:
		return
	}

	ticker := time.NewTicker(roblox.WindowCheckInterval)
	defer ticker.Stop()
	var last roblox.Rect
	var lastFrame image.Image
	var lastOpacity byte
	shown := false
	var lastAppearance appearance.Watermark
	var buffUpdates <-chan struct{}
	if buffs != nil {
		buffUpdates = buffs.source.updates
	}

	for {
		settings := appearance.Watermark{Visible: true, Text: appearance.WatermarkText, Top: opts.Top, Scale: 100, Opacity: 100, BuffScale: 100, BuffOpacity: 100, Font: appearance.FontInter,
			Blocks: appearance.DefaultBlocks(), Sticker: opts.Sticker}
		if opts.Watermark != nil {
			settings = opts.Watermark()
		}
		if settings.Text != lastAppearance.Text || settings.Font != lastAppearance.Font || settings.Accent != lastAppearance.Accent || settings.Started != lastAppearance.Started ||
			settings.BSSStyle != lastAppearance.BSSStyle || settings.Scale != lastAppearance.Scale || settings.Glow != lastAppearance.Glow || settings.Sticker != lastAppearance.Sticker || !slices.Equal(settings.Blocks, lastAppearance.Blocks) {
			payload, _ := json.Marshal(settings)
			js := "window.setWatermarkAppearance(" + string(payload) + ")"
			view.Dispatch(func() { view.Eval(js) })
			lastAppearance = settings
		}
		frame := st.current()
		w, h := int32(frame.Bounds().Dx()), int32(frame.Bounds().Dy())
		next := roblox.Rect{W: w, H: h, Y: settings.Top}
		visible := w > 0 && h > 0 && settings.Visible && (len(settings.Blocks) > 1 ||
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
				position := settings.WatermarkPosition
				if !position.Custom {
					position.CenterX = true
				}
				x, y, fits := appearance.HUDPlacement(position, r.W, r.H, w, h, next.X-r.X, next.Y)
				next.X, next.Y = r.X+x, r.Y+y
				visible = visible && fits
			} else {
				visible = false
			}
		} else {
			sw, _, _ := winapi.GetSystemMetrics.Call(winapi.SM_CXSCREEN)
			next.X = (int32(sw) - w) / 2
		}

		opacity := appearance.OpacityAlpha(settings.Opacity)
		if visible && (frame != lastFrame || opacity != lastOpacity) {
			if paintFrame(hwnd, frame, opacity) {
				lastFrame = frame
				lastOpacity = opacity
			} else {
				visible = false
			}
		}
		if visible {
			if !shown || next != last {
				ok, _, _ := winapi.SetWindowPos.Call(hwnd, winapi.HWND_TOPMOST,
					uintptr(next.X), uintptr(next.Y), 0, 0,
					winapi.SWP_NOACTIVATE|winapi.SWP_NOSIZE|winapi.SWP_SHOWWINDOW)
				shown = ok != 0
				last = next
			}
		} else if shown {
			winapi.ShowWindow.Call(hwnd, winapi.SW_HIDE)
			shown = false
		}

		glow.update(hwnd, next, shown && settings.Glow && !settings.BSSStyle, appearance.AccentRGB(settings.Accent), opacity)
		buffs.update(settings, opts.Target, view)

		select {
		case <-opts.Stop:
			return
		case <-stop:
			return
		case <-opts.WindowUpdates:
		case <-frameUpdates:
		case <-buffUpdates:
		case <-ticker.C:
		}
	}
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

func buildHTML(sticker string, buffs *BuffSource) (string, error) {
	tmpl, err := assets.ReadFile("hud.html")
	if err != nil {
		return "", err
	}

	image := ""
	if sticker != "" {
		image = `<img src="` + sticker + `" alt="">`
	}
	buffCSS, _ := assets.ReadFile("buffs.css")
	buffJS, _ := assets.ReadFile("buffs.js")
	icons := []string{}
	if buffs != nil {
		icons = buffs.icons
	}
	iconJSON, _ := json.Marshal(icons)
	return strings.NewReplacer(
		"{{STICKER}}", image,
		"{{RENDERER}}", appearance.BlockRenderer,
		"{{WATERMARK_CSS}}", appearance.WatermarkCSS,
		"{{INTER}}", base64.StdEncoding.EncodeToString(appearance.Inter),
		"{{FONTS}}", appearance.FontCSS(true),
		"{{BUFF_CSS}}", string(buffCSS),
		"{{BUFF_JS}}", string(buffJS),
		"{{BUFF_ICONS}}", string(iconJSON),
	).Replace(string(tmpl)), nil
}
