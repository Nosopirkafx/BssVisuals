package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"bssvisuals/internal/appearance"
	"bssvisuals/internal/console"
	"bssvisuals/internal/hud"
	"bssvisuals/internal/indicator"
	"bssvisuals/internal/inventoryscan"
	"bssvisuals/internal/nativeui"
	"bssvisuals/internal/overlay"
	"bssvisuals/internal/roblox"
	"bssvisuals/internal/splash"
	"bssvisuals/internal/webui"
	"bssvisuals/internal/winapi"
	"gioui.org/app"
)

const version = "0.1.0"

func main() {
	go func() {
		run()
		os.Exit(0)
	}()
	app.Main()
}

func run() {
	fast := flag.Bool("fast", false, "speed up the startup animation")
	plain := flag.Bool("plain", false, "disable ANSI colors")
	showVersion := flag.Bool("version", false, "print version and exit")
	demo := flag.Bool("demo", false, "show the running dot on the primary screen (UI test)")
	hudDemo := flag.Bool("hud-demo", false, "show the watermark HUD on the primary screen (UI test)")
	hudTop := flag.Int("hud-top", appearance.DefaultWatermarkTop, "watermark top offset in px from the Roblox client top")
	flag.Parse()

	if *showVersion {
		fmt.Println("BSS Visuals", version)
		return
	}

	winapi.SetDPIAware()
	console.SetUTF8()
	console.SetTitle("BSS Visuals")

	if *demo {
		indicator.Run(indicator.Options{Duration: 10 * time.Second})
		return
	}

	if *hudDemo {
		hud.Run(hud.Options{Top: int32(*hudTop), Duration: 10 * time.Second, Sticker: hud.RandomSticker()})
		return
	}

	interactive := console.IsTTY()
	color := interactive && !*plain && console.EnableVT()

	delay := 350 * time.Millisecond
	if *fast {
		delay = 40 * time.Millisecond
	}

	pr := splash.New(color, interactive, delay)
	pr.Banner(version)
	pr.Step("core", "initializing")
	pr.Step("env", "checking environment")
	pr.Step("roblox", "searching window")

	configDir := ""
	if dir, err := os.UserConfigDir(); err == nil {
		configDir = filepath.Join(dir, "BssVisuals")
		if err := webui.PrepareConfigDir(configDir); err != nil {
			fmt.Printf("  [webui] configuration folder unavailable: %v\n", err)
			configDir = ""
		}
	} else {
		fmt.Printf("  [webui] configuration folder unavailable: %v\n", err)
	}
	hwnd := roblox.Find()
	if hwnd == 0 {
		pr.Step("roblox", "not running")
		pr.Note("start Roblox and run BSS Visuals again.")
		return
	}

	pr.Step("roblox", "window found")
	roblox.Focus(hwnd)
	pr.Step("hud", "preparing overlay")
	pr.Ready("BSS Visuals • Running")

	hudUpdates := make(chan struct{}, 1)
	dotUpdates := make(chan struct{}, 1)
	stopWatching := roblox.WatchWindow(hwnd, hudUpdates, dotUpdates)
	defer stopWatching()
	quit := watchRoblox(hwnd)
	trayExit, stopTray, err := winapi.StartTray()
	if err != nil {
		fmt.Printf("  [tray] %v\n", err)
	} else {
		defer stopTray()
	}
	settings, err := webui.Start("", hud.Logo(), int32(*hudTop), hudUpdates, hud.Stickers(), configDir, winapi.OpenFolder)
	if err != nil {
		fmt.Printf("  [webui] settings unavailable: %v\n", err)
	}
	hudReady := make(chan struct{})
	hudOptions := hud.Options{
		Target: hwnd, Top: int32(*hudTop), WindowUpdates: hudUpdates,
		OnReady: func() { close(hudReady) },
	}
	var nativeWindow *nativeui.Window
	if settings != nil {
		defer settings.Close()
		nativeWindow = nativeui.NewWindow(hud.Logo(), nativeui.OverviewInfo{
			Started:          time.UnixMilli(settings.Watermark().Started),
			InventorySaved:   settings.InventorySavedAt,
			UsageCounts:      settings.UsageCounts,
			RecordFeatureUse: settings.RecordFeatureUse,
			OpenDiscord: func() bool {
				return winapi.OpenBrowser("https://discord.gg/ZNEF4YnMJy")
			},
		}, nativeui.WatermarkConnection{Read: settings.Watermark, ReadLibrary: settings.LibrarySnapshot, URL: settings.URL()})
		settings.SetNativeOpener(nativeWindow.Open)
		settings.SetInventoryScanner(func(ctx context.Context) (map[string]int64, error) {
			return inventoryscan.Scan(ctx, hwnd, configDir)
		})
		hudOptions.Watermark = settings.Watermark
		hudOptions.Buffs = hud.NewBuffSource(overlay.BuffIcons())
		stopPrecision := make(chan struct{})
		defer close(stopPrecision)
		go overlay.RunPrecision(hwnd, settings.Watermark, stopPrecision, hudOptions.Buffs.Publish)
	}

	// Точка-индикатор появляется сразу и живёт всё время работы.
	dotOptions := indicator.Options{Target: hwnd, WindowUpdates: dotUpdates}
	if settings != nil {
		dotOptions.Accent = func() string { return settings.Watermark().Accent }
	}
	go indicator.Run(dotOptions)

	pr.Step("hud", "watermark online")
	go hud.Run(hudOptions)

	var webExit <-chan struct{}
	if settings != nil {
		webExit = settings.Exit()
		wait := time.NewTimer(3 * time.Second)
		defer wait.Stop()
		select {
		case <-trayExit:
			return
		case <-quit:
			return
		case <-hudReady:
		case <-wait.C:
		}
		fmt.Printf("  [webui] settings: %s\n", settings.URL())
		if !winapi.OpenBrowser(settings.URL()) {
			fmt.Println("  [webui] open the address in your browser")
		}
		nativeWindow.Open()
	}
	winapi.FreeConsole.Call()
	select {
	case <-trayExit:
	case <-webExit:
	case <-quit:
	}
}

// watchRoblox закрывает канал, когда окно игры уничтожено. Минимизация и
// потеря фокуса не считаются закрытием.
func watchRoblox(hwnd uintptr) <-chan struct{} {
	quit := make(chan struct{})
	go func() {
		ticker := time.NewTicker(500 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			if v, _, _ := winapi.IsWindow.Call(hwnd); v == 0 {
				close(quit)
				return
			}
		}
	}()
	return quit
}
