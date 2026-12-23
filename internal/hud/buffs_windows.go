//go:build windows

package hud

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/png"
	"slices"
	"sync"
	"sync/atomic"

	"bssvisuals/internal/appearance"
	"bssvisuals/internal/roblox"
	"bssvisuals/internal/winapi"
	webview2 "github.com/jchv/go-webview2"
)

// BuffSource передаёт снимки уже распознанных баффов в существующий WebView2.
// До готовности страницы детектор может использовать прежний GDI-рендерер.
type BuffSource struct {
	icons   []string
	mu      sync.Mutex
	rows    []appearance.BuffRow
	updates chan struct{}
	ready   atomic.Bool
}

func NewBuffSource(icons []string) *BuffSource {
	return &BuffSource{icons: icons, updates: make(chan struct{}, 1)}
}

func (s *BuffSource) notify() {
	select {
	case s.updates <- struct{}{}:
	default:
	}
}

func (s *BuffSource) Publish(rows []appearance.BuffRow) bool {
	s.mu.Lock()
	changed := !slices.Equal(s.rows, rows)
	if changed {
		s.rows = slices.Clone(rows)
	}
	s.mu.Unlock()
	if changed {
		s.notify()
	}
	return s.ready.Load()
}

func (s *BuffSource) current() []appearance.BuffRow {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.rows
}

type buffLayer struct {
	hwnd           uintptr
	source         *BuffSource
	mu             sync.Mutex
	frame          image.Image
	frameVersion   int
	requestVersion int
	lastRows       []appearance.BuffRow
	lastScale      int
	lastAccent     string
	lastStyle      bool
	lastPaint      image.Image
	lastOpacity    byte
	lastRect       roblox.Rect
	shown          bool
}

func (b *buffLayer) receive(version int, encoded string) bool {
	if version <= 0 || len(encoded) > 512<<10 {
		return false
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return false
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width < 1 || cfg.Width > 512 || cfg.Height < 1 || cfg.Height > 600 {
		return false
	}
	frame, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		return false
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if version < b.frameVersion {
		return false
	}
	b.frame, b.frameVersion = frame, version
	return true
}

func (b *buffLayer) hide() {
	if b.shown {
		winapi.ShowWindow.Call(b.hwnd, winapi.SW_HIDE)
		b.shown = false
	}
}

func (b *buffLayer) update(settings appearance.Watermark, target uintptr, view webview2.WebView) {
	if b == nil || b.hwnd == 0 || !b.source.ready.Load() {
		return
	}
	rows := b.source.current()
	if !settings.BuffPanel.Enabled || len(rows) == 0 {
		b.lastRows = nil
		b.hide()
		return
	}
	scale := settings.BuffScale
	if !appearance.ValidWatermarkScale(scale) {
		scale = 100
	}
	if !slices.Equal(rows, b.lastRows) || scale != b.lastScale || settings.Accent != b.lastAccent || settings.BSSStyle != b.lastStyle {
		b.requestVersion++
		payload, _ := json.Marshal(struct {
			Version          int                  `json:"version"`
			Rows             []appearance.BuffRow `json:"rows"`
			Scale            int                  `json:"scale"`
			Width, RowHeight int
			Accent           string `json:"accent"`
			BSSStyle         bool   `json:"bssStyle"`
		}{b.requestVersion, rows, scale, scaledBuffDimension(appearance.BuffPanelWidth, scale), scaledBuffDimension(appearance.BuffRowHeight, scale), settings.Accent, settings.BSSStyle})
		js := "window.setBuffPanel(" + string(payload) + ")"
		view.Dispatch(func() { view.Eval(js) })
		b.lastRows, b.lastScale, b.lastAccent, b.lastStyle = rows, scale, settings.Accent, settings.BSSStyle
	}
	if target != 0 && (!alive(target) || !isForeground(target)) {
		b.hide()
		return
	}
	b.mu.Lock()
	frame, version := b.frame, b.frameVersion
	b.mu.Unlock()
	if frame == nil || (!b.shown && version != b.requestVersion) {
		b.hide()
		return
	}
	w, h := int32(frame.Bounds().Dx()), int32(frame.Bounds().Dy())
	next := roblox.Rect{W: w, H: h}
	if target != 0 {
		rect, ok := roblox.ClientRect(target)
		if !ok {
			b.hide()
			return
		}
		x, y, fits := appearance.HUDPlacement(settings.BuffPosition, rect.W, rect.H, w, h, rect.W/2, rect.H/2)
		if !fits {
			b.hide()
			return
		}
		next.X, next.Y = rect.X+x, rect.Y+y
	} else {
		sw, _, _ := winapi.GetSystemMetrics.Call(winapi.SM_CXSCREEN)
		next.X, next.Y = (int32(sw)-w)/2, 180
	}
	opacity := appearance.OpacityAlpha(settings.BuffOpacity)
	if frame != b.lastPaint || opacity != b.lastOpacity {
		if !paintFrame(b.hwnd, frame, opacity) {
			b.hide()
			return
		}
		b.lastPaint, b.lastOpacity = frame, opacity
	}
	if !b.shown || next != b.lastRect {
		ok, _, _ := winapi.SetWindowPos.Call(b.hwnd, winapi.HWND_TOPMOST, uintptr(next.X), uintptr(next.Y), 0, 0, winapi.SWP_NOACTIVATE|winapi.SWP_NOSIZE|winapi.SWP_SHOWWINDOW)
		b.shown = ok != 0
		b.lastRect = next
	}
}

func scaledBuffDimension(base, scale int) int {
	return (base*scale*appearance.BuffPanelBaseScale + 5000) / 10000
}
