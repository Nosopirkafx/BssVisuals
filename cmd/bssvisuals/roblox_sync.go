//go:build windows

package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"bssvisuals/internal/appearance"
	"bssvisuals/internal/hud"
	"bssvisuals/internal/indicator"
	"bssvisuals/internal/overlay"
	"bssvisuals/internal/roblox"
	"bssvisuals/internal/webui"
	"bssvisuals/internal/winapi"
)

const (
	searchInterval         = 500 * time.Millisecond
	detectedSearchInterval = 15 * time.Second
)

type gameConnection struct {
	target   uintptr
	ctx      context.Context
	cancel   context.CancelFunc
	deadline time.Time
	failure  string
}

// syncController разделяет обнаруженное окно и фактически подключённую
// игровую сессию. Только ручное включение запускает оверлеи.
type syncController struct {
	mu         sync.Mutex
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	state      appearance.RobloxSyncState
	target     uintptr
	game       *gameConnection
	closed     bool
	lastSearch time.Time
	find       func() uintptr
	exists     func(uintptr) bool
	runGame    func(context.Context, uintptr, func())
	setStarted func(int64)
}

func newSyncController(find func() uintptr, exists func(uintptr) bool, runGame func(context.Context, uintptr, func()), setStarted func(int64)) *syncController {
	ctx, cancel := context.WithCancel(context.Background())
	c := &syncController{ctx: ctx, cancel: cancel, find: find, exists: exists, runGame: runGame, setStarted: setStarted, state: appearance.RobloxSyncState{Status: appearance.SyncNotDetected}}
	c.wg.Add(1)
	go func() {
		defer c.wg.Done()
		ticker := time.NewTicker(searchInterval)
		defer ticker.Stop()
		for {
			c.poll(time.Now())
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	return c
}

func (c *syncController) State() appearance.RobloxSyncState {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.state
}

func (c *syncController) poll(now time.Time) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	if c.target != 0 && !c.exists(c.target) {
		c.target = 0
		c.state = appearance.RobloxSyncState{Status: appearance.SyncNotDetected}
		c.setStarted(0)
		if c.game != nil {
			c.game.cancel()
		}
	}
	if c.game != nil && c.state.Status == appearance.SyncConnecting && !now.Before(c.game.deadline) {
		c.game.failure = "Roblox Sync timed out. Try again."
		c.state.Status = appearance.SyncDisconnecting
		c.game.cancel()
	}
	if c.game != nil || (c.target != 0 && now.Sub(c.lastSearch) < detectedSearchInterval) {
		c.mu.Unlock()
		return
	}
	c.lastSearch = now
	c.mu.Unlock()
	// Снимок процессов и перечисление окон не удерживают mutex интерфейса.
	target := c.find()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed || c.game != nil {
		return
	}
	if target != 0 && !c.exists(target) {
		target = 0
	}
	if target == c.target {
		return
	}
	c.target = target
	c.state = appearance.RobloxSyncState{Status: appearance.SyncNotDetected}
	if target != 0 {
		c.state.Status = appearance.SyncReady
	}
}

func (c *syncController) SetEnabled(enabled bool) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return fmt.Errorf("BSS Visuals is closing.")
	}
	if !enabled {
		if c.game != nil && c.state.Enabled() {
			c.state = appearance.RobloxSyncState{Status: appearance.SyncDisconnecting}
			c.setStarted(0)
			c.game.cancel()
		}
		return nil
	}
	if c.state.Enabled() {
		return nil
	}
	if c.game != nil {
		return fmt.Errorf("Please wait for the previous connection to close.")
	}
	if c.target == 0 || !c.exists(c.target) {
		c.target = 0
		c.state = appearance.RobloxSyncState{Status: appearance.SyncNotDetected}
		return fmt.Errorf("Roblox is not detected.")
	}
	ctx, cancel := context.WithCancel(c.ctx)
	game := &gameConnection{target: c.target, ctx: ctx, cancel: cancel, deadline: time.Now().Add(15 * time.Second)}
	c.game = game
	c.state = appearance.RobloxSyncState{Status: appearance.SyncConnecting}
	c.wg.Add(1)
	go c.run(game)
	return nil
}

func (c *syncController) run(game *gameConnection) {
	defer c.wg.Done()
	c.runGame(game.ctx, game.target, func() {
		c.mu.Lock()
		defer c.mu.Unlock()
		if c.game != game || game.ctx.Err() != nil || !c.exists(game.target) {
			return
		}
		if c.state.Status != appearance.SyncConnecting {
			return
		}
		started := time.Now().UnixMilli()
		c.state = appearance.RobloxSyncState{Status: appearance.SyncActive, Started: started}
		c.setStarted(started)
	})
	c.mu.Lock()
	defer c.mu.Unlock()
	failed := game.ctx.Err() == nil
	game.cancel()
	if c.game != game {
		return
	}
	c.game = nil
	c.setStarted(0)
	if c.target != 0 && !c.exists(c.target) {
		c.target = 0
	}
	c.state = appearance.RobloxSyncState{Status: appearance.SyncNotDetected}
	if c.target != 0 {
		c.state.Status = appearance.SyncReady
		if game.failure != "" {
			c.state.Message = game.failure
		} else if failed {
			c.state.Message = "Could not sync. Try again."
		}
	}
}

func (c *syncController) ActiveTarget() (uintptr, context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.game == nil || c.state.Status != appearance.SyncActive || c.game.ctx.Err() != nil || !c.exists(c.game.target) {
		return 0, nil
	}
	return c.game.target, c.game.ctx
}

func (c *syncController) Close() {
	c.mu.Lock()
	c.closed = true
	c.cancel()
	c.mu.Unlock()
	done := make(chan struct{})
	go func() { c.wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(3 * time.Second):
	}
}

func runGameOverlays(parent context.Context, target uintptr, settings *webui.Session, hudUpdates chan struct{}, top int32, ready func()) {
	if parent.Err() != nil {
		return
	}
	ctx, cancel := context.WithCancel(parent)
	dotUpdates := make(chan struct{}, 1)
	stopWatch := roblox.WatchWindow(target, hudUpdates, dotUpdates)
	buffs := hud.NewBuffSource(overlay.BuffIcons())
	var workers sync.WaitGroup
	defer func() { cancel(); workers.Wait(); stopWatch() }()
	workers.Add(2)
	go func() {
		defer workers.Done()
		indicator.Run(indicator.Options{Target: target, WindowUpdates: dotUpdates, Stop: ctx.Done(), Accent: func() string { return settings.Watermark().Accent }})
	}()
	go func() {
		defer workers.Done()
		overlay.RunPrecision(target, settings.Watermark, ctx.Done(), buffs.Publish)
	}()
	hud.Run(hud.Options{Target: target, Top: top, WindowUpdates: hudUpdates, Stop: ctx.Done(), Watermark: settings.Watermark, Buffs: buffs, OnReady: ready})
}

func robloxWindowExists(target uintptr) bool { v, _, _ := winapi.IsWindow.Call(target); return v != 0 }
