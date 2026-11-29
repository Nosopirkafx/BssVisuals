package main

import (
	"flag"
	"fmt"
	"time"

	"bssvisuals/internal/console"
	"bssvisuals/internal/overlay"
	"bssvisuals/internal/roblox"
	"bssvisuals/internal/splash"
	"bssvisuals/internal/winapi"
)

const version = "0.1.0"

func main() {
	fast := flag.Bool("fast", false, "speed up the startup animation")
	plain := flag.Bool("plain", false, "disable ANSI colors")
	showVersion := flag.Bool("version", false, "print version and exit")
	demo := flag.Bool("demo", false, "show the ready overlay on the primary screen (UI test)")
	flag.Parse()

	if *showVersion {
		fmt.Println("BSS Visuals", version)
		return
	}

	winapi.SetDPIAware()
	console.SetUTF8()
	console.SetTitle("BSS Visuals")

	if *demo {
		sw, _, _ := winapi.GetSystemMetrics.Call(winapi.SM_CXSCREEN)
		sh, _, _ := winapi.GetSystemMetrics.Call(winapi.SM_CYSCREEN)
		overlay.ShowCentered(0, 0, int32(sw), int32(sh), "BSS Visuals Ready", 5*time.Second)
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
		waitExit()
		return
	}

	pr.Step("roblox", "window found")
	roblox.Focus(hwnd)
	pr.Step("hud", "preparing overlay")
	pr.Ready("BSS Visuals Ready")

	if area, ok := roblox.ClientRect(hwnd); ok {
		overlay.ShowCentered(area.X, area.Y, area.W, area.H, "BSS Visuals Ready", 5*time.Second)
	}

	waitExit()
}

func waitExit() {
	fmt.Print("\n  press enter to exit...")
	fmt.Scanln()
}
