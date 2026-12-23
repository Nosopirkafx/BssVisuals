package nativeui

import (
	"bssvisuals/internal/appearance"
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestOverviewLayout(t *testing.T) {
	s := newShell(nil)
	var ops op.Ops
	for _, width := range []int{900, 1040} {
		for i := range s.overviewUI.updates {
			ops.Reset()
			s.overviewUI.updateIndex = i
			gtx := layout.Context{
				Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
				Constraints: layout.Constraints{Max: image.Pt(width-48, 2000)},
			}
			dims := s.page(gtx)
			t.Logf("Overview at %d dp, update %d: %v dp", width, i+1, dims.Size)
			if dims.Size.X > width-48 || dims.Size.Y > 620-int(headerHeight)-46 {
				t.Logf("HUD: %v", s.hudControl(gtx, false).Size)
				gtx.Constraints.Max.X = int(float32(width-60) * 0.58)
				t.Logf("Quick: %v, Update: %v", s.quickAccess(gtx, false).Size, s.updateLog(gtx, false).Size)
				gtx.Constraints.Max.X = int(float32(width-60) * 0.42)
				t.Logf("Setup: %v, Discord: %v", s.currentSetup(gtx).Size, s.discordCard(gtx, false).Size)
				t.Fatalf("Overview does not fit the default height: %v", dims.Size)
			}
		}
	}
}

func TestOverviewPreviewControls(t *testing.T) {
	s := newShell(nil)
	o := &s.overviewUI
	gtx := layout.Context{}
	o.hudSwitch.Click()
	s.update(gtx)
	if !o.hudPreview {
		t.Fatal("HUD preview switch did not toggle")
	}
	o.previousUpdate.Click()
	s.update(gtx)
	if o.updateIndex != len(o.updates)-1 {
		t.Fatal("previous update must wrap")
	}
	o.nextUpdate.Click()
	s.update(gtx)
	if o.updateIndex != 0 {
		t.Fatal("next update must wrap")
	}
	var ops op.Ops
	gtx.Ops = &ops
	gtx.Now = time.Unix(100, 0)
	gtx.Constraints = layout.Constraints{Max: image.Pt(992, 2000)}
	saved := time.Unix(50, 0)
	o.info.InventorySaved = func() time.Time { return saved }
	profile := "Farm.bssv"
	o.info.ProfileName = func() string { return profile }
	s.overview(gtx, true)
	if o.inventorySaved != saved {
		t.Fatal("Overview did not read the inventory save time")
	}
	if o.profileName != profile {
		t.Fatal("Overview did not read the profile name")
	}
	profile = "Current.bssv"
	gtx.Now = gtx.Now.Add(time.Second)
	ops.Reset()
	s.overview(gtx, true)
	if o.profileName != profile {
		t.Fatal("Overview did not refresh the profile name")
	}
}

func TestOverviewRobloxSyncControls(t *testing.T) {
	s := newShell(nil)
	o := &s.overviewUI
	state := appearance.RobloxSyncState{Status: appearance.SyncNotDetected}
	calls := 0
	o.info.ReadRobloxSync = func() appearance.RobloxSyncState { return state }
	o.info.SetRobloxSync = func(enabled bool) error {
		calls++
		if enabled {
			state.Status = appearance.SyncConnecting
		} else {
			state.Status = appearance.SyncReady
		}
		return nil
	}
	gtx := layout.Context{}
	o.hudSwitch.Click()
	s.update(gtx)
	if calls != 0 || o.hudPreview {
		t.Fatal("undetected toggle allowed")
	}
	state.Status = appearance.SyncReady
	o.hudSwitch.Click()
	s.update(gtx)
	if calls != 1 || !o.hudPreview || o.syncState.Status != appearance.SyncConnecting {
		t.Fatal("connect not requested")
	}
	state.Status = appearance.SyncActive
	s.update(gtx)
	if !o.hudPreview {
		t.Fatal("active state not reflected")
	}
	o.hudSwitch.Click()
	s.update(gtx)
	if calls != 2 || o.hudPreview {
		t.Fatal("disconnect not requested")
	}
}

func TestFrequentShortcuts(t *testing.T) {
	o := newOverviewState()
	if got := o.frequentShortcuts(); len(got) != 4 || got[0].id != "visuals/watermark" {
		t.Fatal("default shortcuts must be stable")
	}
	o.usage = map[string]uint64{"config": 10, "visuals/general": 4, "visuals/hud": 4}
	got := o.frequentShortcuts()
	want := []string{"config", "visuals/hud", "visuals/general", "visuals/watermark"}
	for i := range want {
		if got[i].id != want[i] {
			t.Fatalf("shortcut %d = %s, expected %s", i, got[i].id, want[i])
		}
	}
}

func TestHUDPreviewAnimation(t *testing.T) {
	s := newShell(nil)
	s.motion.easing = "Linear"
	var ops op.Ops
	start := time.Unix(100, 0)
	gtx := layout.Context{
		Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(992, 200)}, Now: start,
	}
	frame := func(at time.Duration) {
		ops.Reset()
		gtx.Now = start.Add(at)
		s.hudControl(gtx, true)
	}
	frame(0)
	s.overviewUI.hudPreview = true
	frame(time.Millisecond)
	frame(61 * time.Millisecond)
	if got := s.overviewUI.hudMotion.value(gtx.Now); got != 0.5 {
		t.Fatalf("switch progress at 60 ms = %v", got)
	}
	s.overviewUI.hudPreview = false
	frame(61 * time.Millisecond)
	if got := s.overviewUI.hudMotion.value(gtx.Now); got != 0.5 {
		t.Fatalf("switch reversal must be continuous, got %v", got)
	}
	frame(181 * time.Millisecond)
	if got := s.overviewUI.hudMotion.value(gtx.Now); got != 0 {
		t.Fatalf("switch did not finish, got %v", got)
	}
	s.motion.enabled = false
	s.overviewUI.hudPreview = true
	frame(182 * time.Millisecond)
	if got := s.overviewUI.hudMotion.value(gtx.Now); got != 1 {
		t.Fatalf("disabled motion must snap, got %v", got)
	}
}

func TestDiscordJoinButton(t *testing.T) {
	s := newShell(nil)
	calls := 0
	s.overviewUI.info.OpenDiscord = func() bool {
		calls++
		return calls > 1
	}
	s.overviewUI.discordJoin.Click()
	s.update(layout.Context{})
	if calls != 1 || !s.overviewUI.discordOpenFailed {
		t.Fatal("Discord action did not report failure")
	}
	s.overviewUI.discordJoin.Click()
	s.update(layout.Context{})
	if calls != 2 || s.overviewUI.discordOpenFailed {
		t.Fatal("Discord action did not retry")
	}
}
