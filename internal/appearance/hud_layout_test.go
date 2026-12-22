package appearance

import "testing"

func TestHUDPlacementAvoidsProtectedAreas(t *testing.T) {
	for _, test := range []struct {
		name         string
		position     HUDPosition
		w, h, x, y   int32
		wantX, wantY int32
	}{
		{"safe preset", HUDPosition{}, 172, 90, 959, 539, 959, 539},
		{"top intersects buff row", HUDPosition{}, 200, 38, 850, 90, 850, 99},
		{"bottom intersects hotbar", HUDPosition{}, 200, 38, 850, 891, 850, 883},
		{"custom extends above screen", HUDPosition{Custom: true, X: 1800, Y: 200}, 200, 38, 0, 0, 1719, 200},
	} {
		t.Run(test.name, func(t *testing.T) {
			x, y, ok := HUDPlacement(test.position, HUDWidth, HUDHeight, test.w, test.h, test.x, test.y)
			if !ok || x != test.wantX || y != test.wantY {
				t.Fatalf("placement = (%d,%d), fits=%t; want (%d,%d)", x, y, ok, test.wantX, test.wantY)
			}
		})
	}
}

func TestHUDPositionScalesWithClient(t *testing.T) {
	p := HUDPosition{Custom: true, X: 1000, Y: 400}
	x, y, ok := HUDPlacement(p, HUDWidth*2, HUDHeight*2, 172, 90, 0, 0)
	if !ok || x != 2000 || y != 800 {
		t.Fatalf("placement = (%d,%d), fits=%t", x, y, ok)
	}
	for _, p := range []HUDPosition{
		{Custom: true, X: 900, Y: 30},
		{Custom: true, X: 1800, Y: 70},
		{Custom: true, X: 200, Y: 700},
		{Custom: true, X: 1000, Y: 990},
		{Custom: true, X: -1, Y: 400},
	} {
		if p.Valid() {
			t.Errorf("accepted protected position %+v", p)
		}
	}
}

func TestHUDPositionRetainsHorizontalCenter(t *testing.T) {
	p := HUDPosition{Custom: true, X: 834, Y: 100, CenterX: true}
	for _, width := range []int32{1920, 1200} {
		for _, panelWidth := range []int32{172, 251, 418, 650} {
			x, _, ok := HUDPlacement(p, width, HUDHeight, panelWidth, 56, 0, 0)
			if !ok || x != (width-panelWidth)/2 {
				t.Errorf("client=%d panel=%d: x=%d fit=%t", width, panelWidth, x, ok)
			}
		}
	}
}
