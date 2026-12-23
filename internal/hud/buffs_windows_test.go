//go:build windows

package hud

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"testing"

	"bssvisuals/internal/appearance"
)

func TestBuffSourceAndFrames(t *testing.T) {
	source := NewBuffSource(nil)
	rows := []appearance.BuffRow{{Name: "Red Boost", Seconds: 12, Duration: 15, Stack: 5}}
	if source.Publish(rows) {
		t.Fatal("WebView2 used before ready")
	}
	rows[0].Seconds = 1
	if source.current()[0].Seconds != 12 {
		t.Fatal("detector can mutate published snapshot")
	}
	<-source.updates
	source.Publish([]appearance.BuffRow{{Name: "Red Boost", Seconds: 12, Duration: 15, Stack: 5}})
	select {
	case <-source.updates:
		t.Fatal("identical frame was queued")
	default:
	}
	source.ready.Store(true)
	if !source.Publish(nil) || len(source.current()) != 0 {
		t.Fatal("clearing did not switch to WebView2")
	}
	var layer buffLayer
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 189, 33))); err != nil {
		t.Fatal(err)
	}
	encoded := base64.StdEncoding.EncodeToString(buf.Bytes())
	if !layer.receive(2, encoded) || layer.receive(1, encoded) || layer.receive(3, "bad image") || layer.frameVersion != 2 {
		t.Fatal("frame versions or validation failed")
	}
	if scaledBuffDimension(172, 100) != 189 || scaledBuffDimension(30, 100) != 33 || scaledBuffDimension(30, 150) != 50 {
		t.Fatal("panel scale differs from HUD editor")
	}
}
