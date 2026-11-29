package main

import (
	"flag"
	"fmt"
	"time"

	"bssvisuals/internal/console"
	"bssvisuals/internal/hud"
	"bssvisuals/internal/indicator"
	"bssvisuals/internal/metrics"
	"bssvisuals/internal/roblox"
	"bssvisuals/internal/splash"
	"bssvisuals/internal/winapi"
)

const version = "0.1.0"

func main() {
	fast := flag.Bool("fast", false, "speed up the startup animation")
	plain := flag.Bool("plain", false, "disable ANSI colors")
	showVersion := flag.Bool("version", false, "print version and exit")
	demo := flag.Bool("demo", false, "show the running dot on the primary screen (UI test)")
	hudDemo := flag.Bool("hud-demo", false, "show the watermark HUD on the primary screen (UI test)")
	hudTop := flag.Int("hud-top", 58, "watermark top offset in px from the Roblox client top")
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
		hud.Run(hud.Options{Top: int32(*hudTop), Duration: 10 * time.Second})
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

	hwnd := roblox.Find()
	if hwnd == 0 {
		pr.Step("roblox", "not running")
		pr.Note("start Roblox and run BSS Visuals again.")
		waitExit(nil)
		return
	}

	pr.Step("roblox", "window found")
	roblox.Focus(hwnd)
	pr.Step("hud", "preparing overlay")
	pr.Ready("BSS Visuals • Running")

	// Точка-индикатор появляется сразу и живёт всё время работы.
	go indicator.Run(indicator.Options{Target: hwnd})

	pr.Step("hud", "watermark online")
	go hud.Run(hud.Options{Target: hwnd, Top: int32(*hudTop)})

	quit := watchRoblox(hwnd)
	waitExit(quit)
	metrics.StopAll()
}

func waitExit(quit <-chan struct{}) {
	fmt.Print("\n  press enter to exit...")
	done := make(chan struct{})
	go func() {
		fmt.Scanln()
		close(done)
	}()
	if quit == nil {
		<-done
		return
	}

	select {
	case <-done:
	case <-quit:
		fmt.Println("\n  [roblox] closed, exiting")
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
