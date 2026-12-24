package nativeui

import (
	"image"
	"image/color"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

type motionChoice struct {
	enabled                bool
	indicator, page, hover time.Duration
	easing                 string
}

func defaultMotionChoice() motionChoice {
	return motionChoice{true, 120 * time.Millisecond, 180 * time.Millisecond, 120 * time.Millisecond, "Ease out"}
}

func (c motionChoice) duration(d time.Duration) time.Duration {
	if !c.enabled {
		return 0
	}
	return d
}

func ease(t float32, curve string) float32 {
	switch curve {
	case "Ease out":
		v := 1 - t
		return 1 - v*v*v
	case "Ease in-out":
		return t * t * (3 - 2*t)
	default:
		return t
	}
}

// tween начинает новое движение с текущего положения, в том числе при
// быстром переключении вкладок или смене направления наведения.
type tween struct {
	from, target float32
	start        time.Time
	duration     time.Duration
	curve        string
	initialized  bool
}

func (t *tween) value(now time.Time) float32 {
	if t.duration <= 0 || !now.Before(t.start.Add(t.duration)) {
		return t.target
	}
	progress := max(0, float32(now.Sub(t.start))/float32(t.duration))
	return t.from + (t.target-t.from)*ease(progress, t.curve)
}

func (t *tween) animating(now time.Time) bool {
	return t.initialized && t.from != t.target && t.duration > 0 && now.Before(t.start.Add(t.duration))
}

func (t *tween) set(gtx layout.Context, target float32, duration time.Duration, curve string) float32 {
	if !t.initialized || duration <= 0 {
		*t = tween{from: target, target: target, initialized: true}
		return target
	}
	if target != t.target || (t.duration > 0 && (duration != t.duration || curve != t.curve)) {
		*t = tween{from: t.value(gtx.Now), target: target, start: gtx.Now, duration: duration, curve: curve, initialized: true}
	}
	if t.from != t.target && gtx.Now.Before(t.start.Add(t.duration)) {
		gtx.Execute(op.InvalidateCmd{})
	}
	return t.value(gtx.Now)
}

func blendColor(a, b color.NRGBA, t float32) color.NRGBA {
	mix := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: mix(a.A, b.A)}
}

func (c motionChoice) presence(gtx layout.Context, t *tween, visible bool) float32 {
	target := float32(0)
	if visible {
		target = 1
	}
	return t.set(gtx, target, c.duration(c.page), c.easing)
}

// Элемент плавно освобождает своё место при исчезновении.
func previewItem(gtx layout.Context, progress float32, draw layout.Widget) layout.Dimensions {
	if progress <= 0 {
		return layout.Dimensions{}
	}
	if progress >= 1 {
		return draw(gtx)
	}
	recording := op.Record(gtx.Ops)
	dims := draw(gtx)
	call := recording.Stop()
	size := image.Pt(int(float32(dims.Size.X)*progress+.5), int(float32(dims.Size.Y)*progress+.5))
	region := clip.Rect{Max: size}.Push(gtx.Ops)
	opacity := paint.PushOpacity(gtx.Ops, progress)
	scale := op.Affine(f32.Affine2D{}.Scale(f32.Point{}, f32.Pt(progress, progress))).Push(gtx.Ops)
	call.Add(gtx.Ops)
	scale.Pop()
	opacity.Pop()
	region.Pop()
	return layout.Dimensions{Size: size}
}

// Оба слоя центрируются в одной области, чтобы карточка не меняла размер.
func previewLayers(gtx layout.Context, progress float32, content, placeholder layout.Widget) layout.Dimensions {
	opacity := paint.PushOpacity(gtx.Ops, progress)
	layout.Center.Layout(gtx, content)
	opacity.Pop()
	if progress < 1 {
		opacity = paint.PushOpacity(gtx.Ops, 1-progress)
		layout.Center.Layout(gtx, placeholder)
		opacity.Pop()
	}
	return layout.Dimensions{Size: gtx.Constraints.Min}
}
