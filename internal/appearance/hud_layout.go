package appearance

const (
	HUDWidth           = 1920
	HUDHeight          = 1080
	BuffPanelWidth     = 172 // Исходная геометрия панели до применения базового масштаба.
	BuffRowHeight      = 30
	BuffPanelBaseScale = 110
)

type HUDPosition struct {
	Custom  bool  `json:"custom"`
	X       int32 `json:"x"`
	Y       int32 `json:"y"`
	CenterX bool  `json:"centerX,omitempty"`
}

type HUDZone struct {
	Left   int32 `json:"left"`
	Top    int32 `json:"top"`
	Right  int32 `json:"right"`
	Bottom int32 `json:"bottom"`
}

// HUDZones — защищённые области на снимке клиента 1920×1080.
var HUDZones = [...]HUDZone{
	{0, 0, 168, 57},
	{659, 21, 1254, 57},
	{0, 57, HUDWidth, 97},
	{0, 97, 333, 169},
	{0, 169, 323, 973},
	{692, 930, 1352, HUDHeight},
}

func (p HUDPosition) Valid() bool {
	if !p.Custom {
		return true
	}
	if p.X < 0 || p.X >= HUDWidth || p.Y < 0 || p.Y >= HUDHeight {
		return false
	}
	for _, z := range HUDZones {
		if p.X >= z.Left && p.X < z.Right && p.Y >= z.Top && p.Y < z.Bottom {
			return false
		}
	}
	return true
}

// HUDPlacement возвращает ближайшую позицию, в которой помещается вся панель.
func HUDPlacement(p HUDPosition, width, height, w, h, defaultX, defaultY int32) (int32, int32, bool) {
	if w <= 0 || h <= 0 || width < w || height < h {
		return 0, 0, false
	}
	x, y := defaultX, defaultY
	if p.Custom {
		x, y = p.X*width/HUDWidth, p.Y*height/HUDHeight
	}
	if p.CenterX {
		x = (width - w) / 2
	}
	x, y = max(0, min(width-w, x)), max(0, min(height-h, y))
	var zones [len(HUDZones)]HUDZone
	xs, ys := []int32{x}, []int32{y}
	for i, z := range HUDZones {
		z = HUDZone{z.Left * width / HUDWidth, z.Top * height / HUDHeight, z.Right * width / HUDWidth, z.Bottom * height / HUDHeight}
		zones[i] = z
		xs, ys = append(xs, z.Left-w, z.Right), append(ys, z.Top-h, z.Bottom)
	}
	bestX, bestY := x, y
	bestDistance := int64(-1)
	bestCentered := false
	for _, py := range ys {
		for _, px := range xs {
			if px < 0 || py < 0 || px+w > width || py+h > height {
				continue
			}
			clear := true
			for _, z := range zones {
				if px < z.Right && px+w > z.Left && py < z.Bottom && py+h > z.Top {
					clear = false
					break
				}
			}
			if !clear {
				continue
			}
			dx, dy := int64(px-x), int64(py-y)
			distance := dx*dx + dy*dy
			if distance == 0 {
				return px, py, true
			}
			centered := p.CenterX && px == x
			if bestDistance < 0 || centered && !bestCentered || centered == bestCentered && distance < bestDistance {
				bestX, bestY, bestDistance = px, py, distance
				bestCentered = centered
			}
		}
	}
	return bestX, bestY, bestDistance >= 0
}
