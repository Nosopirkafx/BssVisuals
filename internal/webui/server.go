package webui

import (
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"bssvisuals/internal/appearance"
)

//go:embed index.html settings.css settings.js crafting.css crafting.js buff_icons/*.png
var assets embed.FS

type Session struct {
	url              string
	server           *http.Server
	mu               sync.Mutex
	watermark        appearance.Watermark
	exit             chan struct{}
	once             sync.Once
	images           []libraryImage
	pinnedImage      string
	activeProfile    string
	defaultSticker   string
	nextImageID      int
	configDir        string
	inventoryScanner InventoryScanner
	inventoryScanMu  sync.Mutex
	nativeOpener     func()
	readRobloxSync   func() appearance.RobloxSyncState
	setRobloxSync    func(bool) error
	usageMu          sync.Mutex
	usage            map[string]uint64
}

// Start открывает настройки на локальном порту до завершения приложения.
func Start(sticker string, logo []byte, top int32, updates chan<- struct{}, builtins map[string]string, configDir string, openFolder func(string) bool) (*Session, error) {
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	host := listener.Addr().String()
	s := &Session{
		url: "http://" + host, exit: make(chan struct{}),
		configDir: configDir,
		watermark: appearance.Watermark{
			Visible: true, Text: appearance.WatermarkText, Top: top, Scale: 100,
			BuffPanel: appearance.BuffPanelSettings{Precision: true},
			Opacity:   100, BuffScale: 100, BuffOpacity: 100,
			Font: appearance.FontInter, Accent: appearance.AccentHoney,
			Blocks: appearance.DefaultBlocks(), Sticker: sticker, Started: time.Now().UnixMilli(),
		},
	}

	mux := http.NewServeMux()
	s.registerLibrary(mux, builtins, updates)
	s.registerProfiles(mux, updates, openFolder)
	s.registerCrafting(mux, openFolder)
	s.loadUsage()
	s.registerUsage(mux)
	s.registerRobloxSync(mux)
	mux.HandleFunc("GET /blocks.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		io.WriteString(w, appearance.BlockRenderer)
	})
	mux.HandleFunc("GET /watermark.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		io.WriteString(w, appearance.WatermarkCSS)
	})
	for path, name := range map[string]string{
		"/{$}": "index.html", "/settings.css": "settings.css", "/settings.js": "settings.js",
		"/crafting.css": "crafting.css", "/crafting.js": "crafting.js",
	} {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			http.ServeFileFS(w, r, assets, name)
		})
	}
	mux.HandleFunc("GET /inter.woff2", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "font/woff2")
		w.Write(appearance.Inter)
	})
	mux.HandleFunc("GET /fonts.css", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		io.WriteString(w, appearance.FontCSS(false))
	})
	mux.HandleFunc("GET /fonts/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimSuffix(r.PathValue("name"), ".ttf")
		if !appearance.ValidFont(name) {
			http.NotFound(w, r)
			return
		}
		data, err := appearance.Font(name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "font/ttf")
		w.Write(data)
	})
	mux.HandleFunc("GET /logo.webp", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/webp")
		w.Write(logo)
	})
	mux.HandleFunc("GET /buff-icons/{name}", func(w http.ResponseWriter, r *http.Request) {
		name := r.PathValue("name")
		if !strings.HasSuffix(name, ".png") || strings.ContainsAny(name, "/\\") {
			http.NotFound(w, r)
			return
		}
		path := "buff_icons/" + name
		if info, err := fs.Stat(assets, path); err != nil || info.IsDir() {
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, assets, path)
	})
	mux.HandleFunc("GET /api/hud-layout", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"width": appearance.HUDWidth, "height": appearance.HUDHeight,
			"buffWidth": appearance.BuffPanelWidth, "buffRowHeight": appearance.BuffRowHeight,
			"buffBaseScale": appearance.BuffPanelBaseScale,
			"zones":         appearance.HUDZones,
		})
	})
	mux.HandleFunc("GET /api/watermark", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s.Watermark())
	})
	mux.HandleFunc("PUT /api/watermark", func(w http.ResponseWriter, r *http.Request) {
		var change struct {
			BuffPanel         *appearance.BuffPanelSettings `json:"buffPanel"`
			WatermarkPosition *appearance.HUDPosition       `json:"watermarkPosition"`
			BuffPosition      *appearance.HUDPosition       `json:"buffPosition"`
			Visible           *bool                         `json:"visible"`
			Text              *string                       `json:"text"`
			Top               *int32                        `json:"top"`
			Bottom            *bool                         `json:"bottom"`
			Scale             *int                          `json:"scale"`
			Opacity           *int                          `json:"opacity"`
			BuffScale         *int                          `json:"buffScale"`
			BuffOpacity       *int                          `json:"buffOpacity"`
			Font              *string                       `json:"font"`
			BSSStyle          *bool                         `json:"bssStyle"`
			Accent            *string                       `json:"accent"`
			Glow              *bool                         `json:"glow"`
			Blocks            *[]string                     `json:"blocks"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&change) != nil || decoder.Decode(new(any)) != io.EOF ||
			(change.BuffPanel == nil && change.WatermarkPosition == nil && change.BuffPosition == nil && change.Visible == nil && change.Text == nil && change.Top == nil && change.Bottom == nil && change.Scale == nil && change.Opacity == nil && change.BuffScale == nil && change.BuffOpacity == nil && change.Font == nil && change.BSSStyle == nil && change.Accent == nil && change.Glow == nil && change.Blocks == nil) {
			http.Error(w, "Invalid watermark setting", http.StatusBadRequest)
			return
		}
		if change.Text != nil {
			text := strings.TrimSpace(*change.Text)
			if !validWatermarkText(text) {
				http.Error(w, "Use 1–32 characters for the watermark text", http.StatusBadRequest)
				return
			}
			change.Text = &text
		}
		if change.Top != nil && (*change.Top < 0 || *change.Top > 240) {
			http.Error(w, "Use a top offset between 0 and 240 px", http.StatusBadRequest)
			return
		}
		if change.Scale != nil && !appearance.ValidWatermarkScale(*change.Scale) {
			http.Error(w, "Unknown watermark scale", http.StatusBadRequest)
			return
		}
		if change.BuffScale != nil && !appearance.ValidWatermarkScale(*change.BuffScale) {
			http.Error(w, "Unknown buff panel scale", http.StatusBadRequest)
			return
		}
		if (change.Opacity != nil && !appearance.ValidOpacity(*change.Opacity)) || (change.BuffOpacity != nil && !appearance.ValidOpacity(*change.BuffOpacity)) {
			http.Error(w, "Use opacity between 0 and 100 percent", http.StatusBadRequest)
			return
		}
		if change.Font != nil {
			if !appearance.ValidFont(*change.Font) {
				http.Error(w, "Unknown font", http.StatusBadRequest)
				return
			}
		}
		if change.Accent != nil && !validAccent(*change.Accent) {
			http.Error(w, "Unknown accent", http.StatusBadRequest)
			return
		}
		if change.Blocks != nil && !validBlocks(*change.Blocks) {
			http.Error(w, "Choose each supported block at most once", http.StatusBadRequest)
			return
		}
		for _, position := range []*appearance.HUDPosition{change.WatermarkPosition, change.BuffPosition} {
			if position != nil && !position.Valid() {
				http.Error(w, "Place the HUD outside the protected zones.", http.StatusBadRequest)
				return
			}
		}
		s.mu.Lock()
		previous := s.watermark
		if change.BuffPanel != nil {
			s.watermark.BuffPanel = *change.BuffPanel
		}
		if change.WatermarkPosition != nil {
			s.watermark.WatermarkPosition = *change.WatermarkPosition
		}
		if change.BuffPosition != nil {
			s.watermark.BuffPosition = *change.BuffPosition
		}
		if change.Visible != nil {
			s.watermark.Visible = *change.Visible
		}
		if change.Text != nil {
			s.watermark.Text = *change.Text
		}
		if change.Top != nil {
			s.watermark.Top = *change.Top
		}
		if change.Bottom != nil {
			s.watermark.Bottom = *change.Bottom
		}
		if change.Scale != nil {
			s.watermark.Scale = *change.Scale
		}
		if change.Opacity != nil {
			s.watermark.Opacity = *change.Opacity
		}
		if change.BuffScale != nil {
			s.watermark.BuffScale = *change.BuffScale
		}
		if change.BuffOpacity != nil {
			s.watermark.BuffOpacity = *change.BuffOpacity
		}
		if change.Font != nil {
			s.watermark.Font = *change.Font
		}
		if change.BSSStyle != nil {
			s.watermark.BSSStyle = *change.BSSStyle
		}
		if change.Accent != nil {
			s.watermark.Accent = *change.Accent
		}
		if change.Glow != nil {
			s.watermark.Glow = *change.Glow
		}
		if change.Blocks != nil {
			s.watermark.Blocks = *change.Blocks
		}
		if change.BuffPanel != nil || change.WatermarkPosition != nil || change.BuffPosition != nil || change.Text != nil || change.Top != nil || change.Bottom != nil || change.Scale != nil || change.Opacity != nil || change.BuffScale != nil || change.BuffOpacity != nil || change.Font != nil || change.BSSStyle != nil || change.Accent != nil || change.Glow != nil || change.Blocks != nil {
			if err := s.saveConfig(); err != nil {
				s.watermark = previous
				s.mu.Unlock()
				writeConfigError(w, err)
				return
			}
		}
		state := s.watermark
		s.mu.Unlock()
		select {
		case updates <- struct{}{}:
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(state)
	})
	mux.HandleFunc("POST /api/native/open", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		open := s.nativeOpener
		s.mu.Unlock()
		if open == nil {
			http.Error(w, "Native UI is unavailable.", http.StatusServiceUnavailable)
			return
		}
		open()
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/exit", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
		s.RequestExit()
	})

	s.server = &http.Server{
		ReadHeaderTimeout: 3 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; object-src 'none'; base-uri 'none'")
			if r.Host != host {
				http.Error(w, "Invalid settings address", http.StatusForbidden)
				return
			}
			if r.Method != http.MethodGet && r.Method != http.MethodHead {
				if r.Header.Get("Origin") != s.url || !strings.EqualFold(r.Header.Get("Content-Type"), "application/json") {
					http.Error(w, "Request must come from the settings page", http.StatusForbidden)
					return
				}
			}
			mux.ServeHTTP(w, r)
		}),
	}
	go s.server.Serve(listener)
	return s, nil
}

func validWatermarkText(text string) bool {
	return strings.TrimSpace(text) != "" && utf8.RuneCountInString(text) <= 32 &&
		strings.IndexFunc(text, unicode.IsControl) == -1
}

func validAccent(accent string) bool {
	switch accent {
	case appearance.AccentHoney, appearance.AccentMint, appearance.AccentLilac,
		appearance.AccentSky, appearance.AccentRose, appearance.AccentPeach:
		return true
	default:
		return false
	}
}

func validBlocks(blocks []string) bool {
	seen := map[string]bool{}
	for _, kind := range blocks {
		switch kind {
		case "image", "text", "clock", "session":
			if !seen[kind] {
				seen[kind] = true
				continue
			}
		}
		return false
	}
	return true
}

func writeConfigError(w http.ResponseWriter, err error) {
	fmt.Printf("  [webui] could not save configuration: %v\n", err)
	http.Error(w, "Could not save settings.", http.StatusInternalServerError)
}

func (s *Session) URL() string { return s.url }

func (s *Session) SetNativeOpener(open func()) {
	s.mu.Lock()
	s.nativeOpener = open
	s.mu.Unlock()
}

func (s *Session) Watermark() appearance.Watermark {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.watermark
}

func (s *Session) SetSessionStarted(started int64) {
	s.mu.Lock()
	s.watermark.Started = started
	s.mu.Unlock()
}

func (s *Session) RequestExit() { s.once.Do(func() { close(s.exit) }) }

func (s *Session) Exit() <-chan struct{} { return s.exit }

func (s *Session) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if s.server.Shutdown(ctx) != nil {
		s.server.Close()
	}
}
