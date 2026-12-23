//go:build windows

package main

import (
	"bssvisuals/internal/appearance"
	"context"
	"sync/atomic"
	"testing"
	"time"
)

func TestRobloxSyncLifecycle(t *testing.T) {
	var target atomic.Uintptr
	var searches atomic.Int32
	var started atomic.Int64
	ready := make(chan func(), 4)
	c := newSyncController(func() uintptr { searches.Add(1); return target.Load() }, func(hwnd uintptr) bool { return hwnd != 0 && hwnd == target.Load() }, func(ctx context.Context, _ uintptr, connected func()) { ready <- connected; <-ctx.Done() }, started.Store)
	defer c.Close()
	if c.SetEnabled(true) == nil {
		t.Fatal("sync enabled without Roblox")
	}
	target.Store(123)
	c.poll(time.Now())
	if c.State().Status != appearance.SyncReady {
		t.Fatalf("found: %+v", c.State())
	}
	before := searches.Load()
	c.poll(time.Now().Add(time.Second))
	if searches.Load() != before {
		t.Fatal("known window was enumerated too quickly")
	}
	if err := c.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if c.State().Status != appearance.SyncConnecting {
		t.Fatal("missing connecting state")
	}
	if active, _ := c.ActiveTarget(); active != 0 {
		t.Fatal("scanner enabled before connecting")
	}
	select {
	case connected := <-ready:
		connected()
	case <-time.After(time.Second):
		t.Fatal("game did not start")
	}
	if c.State().Status != appearance.SyncActive || started.Load() == 0 {
		t.Fatal("sync did not activate")
	}
	active, gameCtx := c.ActiveTarget()
	if active != 123 {
		t.Fatal("wrong scanner target")
	}
	c.SetEnabled(false)
	if gameCtx.Err() == nil || started.Load() != 0 {
		t.Fatal("disconnect did not cancel game and reset timer")
	}
	waitSyncStatus(t, c, appearance.SyncReady)
	if err := c.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	select {
	case connected := <-ready:
		connected()
	case <-time.After(time.Second):
		t.Fatal("second game did not start")
	}
	target.Store(0)
	c.poll(time.Now())
	waitSyncStatus(t, c, appearance.SyncNotDetected)
	if active, _ := c.ActiveTarget(); active != 0 {
		t.Fatal("closed game still usable")
	}
	// Waiting until old workers finish is required before detecting a replacement.
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		c.mu.Lock()
		done := c.game == nil
		c.mu.Unlock()
		if done {
			break
		}
		time.Sleep(time.Millisecond)
	}
	target.Store(456)
	c.poll(time.Now())
	waitSyncStatus(t, c, appearance.SyncReady)
	select {
	case <-ready:
		t.Fatal("replacement connected automatically")
	default:
	}
}

func waitSyncStatus(t *testing.T, c *syncController, status string) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for time.Now().Before(deadline) {
		if c.State().Status == status {
			return
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("state=%+v want %s", c.State(), status)
}
