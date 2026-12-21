//go:build windows

package inventoryscan

import (
	"context"
	"errors"
	"hash/fnv"
	"image"
	"runtime"
	"time"
	"unsafe"

	"bssvisuals/internal/roblox"
	"bssvisuals/internal/winapi"
)

// Scan работает с видимой панелью инвентаря в одном окне Roblox.
func Scan(ctx context.Context, hwnd uintptr, configDir string) (counts map[string]int64, scanErr error) {
	trace := startTrace(configDir)
	defer func() { trace.finish(counts, scanErr) }()
	trace.log("start: hwnd=%d", hwnd)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	t, err := loadTemplates()
	if err != nil {
		return nil, errors.New("Inventory recognition data is unavailable.")
	}
	previousWindow, _, _ := winapi.GetForegroundWindow.Call()
	if err := awaitRoblox(ctx, hwnd); err != nil {
		return nil, err
	}
	trace.log("Roblox focused")
	ctx, cancel := context.WithTimeout(ctx, 55*time.Second)
	defer cancel()
	rect, ok := roblox.ClientRect(hwnd)
	trace.log("client: %+v valid=%t", rect, ok)
	if !ok || rect.W < 340 || rect.H < 380 {
		return nil, errors.New("Make the Roblox window larger and try again.")
	}
	original, restore := winapi.CursorPosition()
	var last winapi.POINT
	moved := false
	defer func() {
		current, ok := winapi.CursorPosition()
		if restore && moved && ok && current == last && foreground(hwnd) {
			winapi.MoveCursor(original)
		}
		if previousWindow != 0 && previousWindow != hwnd && foreground(hwnd) && !winapi.EscapeHeld() {
			winapi.SetForegroundWindow.Call(previousWindow)
		}
	}()
	snapshot := func() (*image.RGBA, error) {
		if !foreground(hwnd) || ctx.Err() != nil || winapi.EscapeHeld() {
			return nil, scanStopped()
		}
		current, ok := roblox.ClientRect(hwnd)
		if !ok || current != rect {
			return nil, errors.New("The Roblox window moved during the scan. Try again.")
		}
		return capture(rect)
	}
	tooltipMissing := errors.New("The Eggs/Items tooltip did not appear.")
	var p panel
	const cursorDrift = 8
	hoverVerified := false
	screenPoint := func(pt image.Point) winapi.POINT {
		return winapi.POINT{X: rect.X + int32(pt.X), Y: rect.Y + int32(pt.Y)}
	}
	moveTo := func(pos winapi.POINT) error {
		if !foreground(hwnd) || ctx.Err() != nil || winapi.EscapeHeld() {
			return scanStopped()
		}
		if moved {
			current, ok := winapi.CursorPosition()
			if !ok || !mouseNear(current, last, cursorDrift) {
				return scanStopped()
			}
		}
		if winapi.MouseTarget(pos) != hwnd || !winapi.InventoryMouseMove(pos) {
			return errors.New("Could not move the cursor over the Roblox inventory.")
		}
		last, moved = pos, true
		if !pause(ctx, 40*time.Millisecond) {
			return scanStopped()
		}
		current, ok := winapi.CursorPosition()
		if !ok || !mouseNear(current, pos, cursorDrift) {
			trace.log("cursor movement missed: expected=%+v observed=%+v valid=%t", pos, current, ok)
			return errors.New("The cursor could not stay over the inventory. Release mouse lock or open the inventory and try again.")
		}
		return nil
	}
	approach := func(target image.Point) error {
		current, ok := winapi.CursorPosition()
		if !ok {
			return scanStopped()
		}
		start := image.Pt(int(current.X-rect.X), int(current.Y-rect.Y))
		if !start.In(image.Rect(0, 0, int(rect.W), int(rect.H))) {
			start = p.point(57, 27)
			if err := moveTo(screenPoint(start)); err != nil {
				return err
			}
		}
		delta := target.Sub(start)
		steps := max(1, (max(abs(delta.X), abs(delta.Y))+23)/24)
		for i := 1; i <= steps; i++ {
			if err := moveTo(screenPoint(start.Add(delta.Mul(i).Div(steps)))); err != nil {
				return err
			}
		}
		return nil
	}
	hoverToEgg := func(pt image.Point) error {
		if err := approach(p.point(57, 27)); err != nil {
			return err
		}
		if err := approach(pt); err != nil {
			return err
		}
		if !pause(ctx, 220*time.Millisecond) {
			return scanStopped()
		}
		for attempt := 0; attempt < 4; attempt++ {
			hoverFrame, err := snapshot()
			if err != nil {
				return err
			}
			if p.hasEggTooltip(hoverFrame) {
				hoverVerified = true
				trace.log("Eggs/Items tooltip confirmed")
				return nil
			}
			if attempt == 3 {
				trace.frame("tooltip missing", hoverFrame, p)
			}
			if !pause(ctx, 110*time.Millisecond) {
				return scanStopped()
			}
		}
		return tooltipMissing
	}
	touch := func(pt image.Point, wheel int32) error {
		if !foreground(hwnd) || ctx.Err() != nil || winapi.EscapeHeld() {
			return scanStopped()
		}
		if moved {
			current, ok := winapi.CursorPosition()
			if !ok || !mouseNear(current, last, cursorDrift) {
				return scanStopped()
			}
		}
		pos := screenPoint(pt)
		if pt.X < 0 || pt.Y < 0 || pt.X >= int(rect.W) || pt.Y >= int(rect.H) ||
			winapi.MouseTarget(pos) != hwnd {
			return errors.New("The Roblox inventory is covered by another window.")
		}
		if wheel == 0 {
			if err := hoverToEgg(pt); err != nil {
				return err
			}
		} else if !moved || last != pos {
			if err := approach(pt); err != nil {
				return err
			}
		}
		if !foreground(hwnd) || ctx.Err() != nil || winapi.EscapeHeld() {
			return scanStopped()
		}
		current, cursorOK := winapi.CursorPosition()
		currentRect, rectOK := roblox.ClientRect(hwnd)
		if !cursorOK || !mouseNear(current, pos, cursorDrift) || !rectOK || currentRect != rect || winapi.MouseTarget(current) != hwnd {
			return errors.New("The cursor could not stay over the inventory. Release mouse lock or open the inventory and try again.")
		}
		if wheel != 0 {
			view, err := snapshot()
			if err != nil {
				return err
			}
			if !p.open(view) || !p.rowBand(view, int(current.Y-rect.Y)) {
				trace.frame("scroll target not in inventory row", view, p)
				return errors.New("Could not confirm the cursor is over an inventory row.")
			}
			if winapi.InventoryMouseWheel(wheel) {
				return nil
			}
			return errors.New("Windows did not send the inventory input to Roblox.")
		}
		// Проверяем свежий кадр непосредственно перед кликом.
		hoverFrame, err := snapshot()
		if err != nil {
			return err
		}
		if p.open(hoverFrame) {
			return nil
		}
		if !p.hasEggTooltip(hoverFrame) {
			return tooltipMissing
		}
		current, cursorOK = winapi.CursorPosition()
		if !cursorOK || !mouseNear(current, pos, cursorDrift) || !foreground(hwnd) ||
			winapi.MouseTarget(current) != hwnd || ctx.Err() != nil || winapi.EscapeHeld() {
			return scanStopped()
		}
		if !mouseNear(current, pos, 3) {
			return tooltipMissing
		}
		if !winapi.InventoryMouseButton(true) {
			return errors.New("Windows did not send the inventory click to Roblox.")
		}
		const clickHold = 55 * time.Millisecond
		active := pause(ctx, clickHold)
		// Отпускаем кнопку и при отмене, чтобы она не осталась зажатой.
		if !winapi.InventoryMouseButton(false) {
			winapi.InventoryMouseButton(false)
			return errors.New("Windows could not release the left mouse button.")
		}
		if !active {
			return scanStopped()
		}
		return nil
	}

	frame, err := snapshot()
	if err != nil {
		return nil, err
	}
	p, ok = locatePanel(frame, t)
	if !ok || !p.open(frame) {
		if opened, found := locateOpenPanel(frame); found {
			p, ok = opened, true
		}
	}
	if !ok {
		trace.frame("no inventory anchor", frame, panel{})
		return nil, errors.New("The Bee Swarm Simulator inventory icon was not found. Make sure the game is loaded.")
	}
	trace.frame("initial", frame, p)
	if !p.point(322, 217).In(frame.Bounds()) {
		return nil, errors.New("Make the Roblox window larger so the inventory fits.")
	}
	waitForPanel := func(delay time.Duration, relocate bool) (*image.RGBA, error) {
		deadline := time.Now().Add(delay)
		for {
			if p.open(frame) {
				return frame, nil
			}
			if time.Now().After(deadline) {
				if relocate {
					if opened, found := locateOpenPanel(frame); found {
						p = opened
						return frame, nil
					}
				}
				trace.frame("panel not confirmed", frame, p)
				return nil, nil
			}
			if !pause(ctx, 90*time.Millisecond) {
				return nil, scanStopped()
			}
			var err error
			frame, err = snapshot()
			if err != nil {
				return nil, err
			}
		}
	}
	if !p.open(frame) {
		var clickErr error
		for _, offset := range []image.Point{{X: 30, Y: 27}, {X: 35, Y: 23}, {X: 25, Y: 32}, {X: 32, Y: 18}} {
			clickErr = touch(p.point(offset.X, offset.Y), 0)
			if !errors.Is(clickErr, tooltipMissing) {
				break
			}
		}
		if clickErr != nil {
			return nil, clickErr
		}
		opened, err := waitForPanel(2*time.Second, true)
		if err != nil {
			return nil, err
		}
		if opened == nil {
			return nil, errors.New("Could not confirm the inventory panel after clicking its icon. Leave the inventory open and scan again.")
		}
		frame = opened
		trace.frame("inventory opened", frame, p)
	}

	if !hoverVerified {
		if err := hoverToEgg(p.point(30, 27)); err != nil {
			return nil, err
		}
		frame, err = snapshot()
		if err != nil {
			return nil, err
		}
	}
	// Прокрутка разрешена только в подтверждённой панели.
	scroll := func(wheel int32) (*image.RGBA, error) {
		if !p.open(frame) {
			return nil, errors.New("The inventory is no longer visible.")
		}
		trace.log("scroll: delta=%d", wheel)
		if start, end, ok := p.thumb(frame); ok {
			trace.log("scrollbar before: top=%d bottom=%d", start, end)
		}
		target := p.point(140, 194)
		for y := target.Y; y < p.bottom(frame)-int(12*p.scale); y += 3 {
			if p.rowBand(frame, y-10) && p.rowBand(frame, y) && p.rowBand(frame, y+10) {
				target.Y = y
				break
			}
		}
		if err := touch(target, wheel); err != nil {
			return nil, err
		}
		if !pause(ctx, 280*time.Millisecond) {
			return nil, scanStopped()
		}
		next, err := snapshot()
		if err != nil {
			return nil, err
		}
		frame = next
		return waitForPanel(3*time.Second, true)
	}
	inventory := make(map[string]int64)
	conflict := make(map[string]bool)
	readFrame := func() {
		trace.frame("read rows", frame, p)
		rows := p.rows(frame, t)
		trace.log("visible rows: %+v", rows)
		for _, row := range rows {
			if !row.read || conflict[row.item] {
				continue
			}
			if previous, known := inventory[row.item]; known && previous != row.count {
				delete(inventory, row.item)
				conflict[row.item] = true
			} else {
				inventory[row.item] = row.count
			}
		}
	}
	panelLost := errors.New("The inventory panel could no longer be confirmed after scrolling.")
	topStill := 0
	for i := 0; i < 40; i++ {
		readFrame()
		before := p.signature(frame)
		frame, err = scroll(240)
		if err != nil {
			return inventory, err
		}
		if frame == nil {
			return inventory, panelLost
		}
		if p.signature(frame) == before {
			topStill++
			if topStill >= 2 {
				if start, _, known := p.thumb(frame); known && start > p.point(0, 90).Y {
					return inventory, errors.New("The inventory did not scroll toward the top. See scan logs.")
				}
				break
			}
		} else {
			topStill = 0
		}
	}

	stationary := 0
	for i := 0; i < 100; i++ {
		if !p.open(frame) {
			return inventory, panelLost
		}
		readFrame()
		if stationary >= 2 {
			if _, end, known := p.thumb(frame); known && end < p.bottom(frame)-int(24*p.scale) {
				return inventory, errors.New("The inventory stopped scrolling before the bottom. See scan logs.")
			}
			break
		}
		if len(inventory) == len(t.Names) {
			break
		}
		before := p.signature(frame)
		frame, err = scroll(-120)
		if err != nil {
			return inventory, err
		}
		if frame == nil {
			return inventory, panelLost
		}
		if p.signature(frame) == before {
			stationary++
		} else {
			stationary = 0
		}
	}
	if len(inventory) == 0 {
		return nil, errors.New("No inventory counts were recognized. Open scan logs to inspect the attempt.")
	}
	return inventory, nil
}

func awaitRoblox(ctx context.Context, hwnd uintptr) error {
	const focusWait = 20 * time.Second
	const interval = 125 * time.Millisecond
	const automaticAttempts = 6
	deadline := time.Now().Add(focusWait)
	flashing := false
	switchTried := false
	defer func() {
		if flashing {
			winapi.FlashTaskbar(hwnd, false)
		}
	}()

	if hwnd == 0 {
		return errors.New("The Roblox window is no longer available.")
	}
	if minimized, _, _ := winapi.IsIconic.Call(hwnd); minimized != 0 {
		winapi.ShowWindowAsync.Call(hwnd, winapi.SW_RESTORE)
	}
	stable := 0
	for tick := 0; time.Now().Before(deadline); tick++ {
		if ctx.Err() != nil || winapi.EscapeHeld() {
			return scanStopped()
		}
		if valid, _, _ := winapi.IsWindow.Call(hwnd); valid == 0 {
			return errors.New("The Roblox window is no longer available.")
		}
		minimized, _, _ := winapi.IsIconic.Call(hwnd)
		if minimized == 0 && foreground(hwnd) {
			stable++
			if stable >= 3 {
				return nil
			}
		} else {
			stable = 0
			if tick < automaticAttempts*2 && tick%2 == 0 && minimized == 0 {
				roblox.Focus(hwnd)
			} else if tick >= automaticAttempts*2 && minimized == 0 && !switchTried {
				switchTried = true
				// Дополнительная попытка по явному запросу из интерфейса.
				if winapi.SwitchToThisWindow.Find() == nil {
					winapi.SwitchToThisWindow.Call(hwnd, 0)
				}
			} else if tick >= automaticAttempts*2 && !flashing {
				winapi.FlashTaskbar(hwnd, true)
				flashing = true
			}
		}
		if !pause(ctx, interval) {
			return scanStopped()
		}
	}
	return errors.New("Roblox did not come to the front. Start the scan and select the flashing Roblox button on the taskbar within 20 seconds.")
}

func mouseNear(current, expected winapi.POINT, tolerance int64) bool {
	dx := int64(current.X) - int64(expected.X)
	dy := int64(current.Y) - int64(expected.Y)
	return dx >= -tolerance && dx <= tolerance && dy >= -tolerance && dy <= tolerance &&
		dx*dx+dy*dy <= tolerance*tolerance
}

func foreground(hwnd uintptr) bool {
	fg, _, _ := winapi.GetForegroundWindow.Call()
	root, _, _ := winapi.GetAncestor.Call(fg, winapi.GA_ROOT)
	return hwnd != 0 && (fg == hwnd || root == hwnd)
}

func scanStopped() error {
	return errors.New("Scan stopped. Keep Roblox in front and leave the mouse still while scanning.")
}

func pause(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	keys := time.NewTicker(25 * time.Millisecond)
	defer keys.Stop()
	for {
		select {
		case <-ctx.Done():
			return false
		case <-timer.C:
			return !winapi.EscapeHeld()
		case <-keys.C:
			if winapi.EscapeHeld() {
				return false
			}
		}
	}
}

func (p panel) signature(im *image.RGBA) uint64 {
	h := fnv.New64a()
	box := p.box(98, 72, 303, 1500).Intersect(im.Bounds())
	box.Max.Y = min(box.Max.Y, p.bottom(im))
	for y := box.Min.Y; y < box.Max.Y; y += 3 {
		inList := p.rowBand(im, y)
		for x := box.Min.X; x < box.Max.X; x += 3 {
			var value byte
			if inList {
				r, g, b := rgb(im, x, y)
				if r < 100 && g < 115 && b < 130 {
					value = 1
				}
			}
			h.Write([]byte{value})
		}
	}
	return h.Sum64()
}

func capture(rect roblox.Rect) (*image.RGBA, error) {
	w, h := min(rect.W, 700), min(rect.H, 1500)
	err := errors.New("Could not capture the Roblox window.")
	screen, _, _ := winapi.GetDC.Call(0)
	if screen == 0 {
		return nil, err
	}
	defer winapi.ReleaseDC.Call(0, screen)
	dc, _, _ := winapi.CreateCompatibleDC.Call(screen)
	if dc == 0 {
		return nil, err
	}
	defer winapi.DeleteDC.Call(dc)
	info := winapi.BITMAPINFO{BmiHeader: winapi.BITMAPINFOHEADER{
		BiSize: uint32(unsafe.Sizeof(winapi.BITMAPINFOHEADER{})), BiWidth: w, BiHeight: -h,
		BiPlanes: 1, BiBitCount: 32, BiCompression: winapi.BI_RGB,
	}}
	var bits unsafe.Pointer
	bitmap, _, _ := winapi.CreateDIBSection.Call(screen, uintptr(unsafe.Pointer(&info)), winapi.DIB_RGB_COLORS, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 || bits == nil {
		return nil, err
	}
	defer winapi.DeleteObject.Call(bitmap)
	old, _, _ := winapi.SelectObject.Call(dc, bitmap)
	if old == 0 || old == ^uintptr(0) {
		return nil, err
	}
	defer winapi.SelectObject.Call(dc, old)
	if ok, _, _ := winapi.BitBlt.Call(dc, 0, 0, uintptr(w), uintptr(h), screen, uintptr(rect.X), uintptr(rect.Y), winapi.SRCCOPY); ok == 0 {
		return nil, err
	}
	winapi.GdiFlush.Call()
	im := image.NewRGBA(image.Rect(0, 0, int(w), int(h)))
	raw := unsafe.Slice((*byte)(bits), len(im.Pix))
	for i := 0; i < len(raw); i += 4 {
		im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3] = raw[i+2], raw[i+1], raw[i], 255
	}
	return im, nil
}
