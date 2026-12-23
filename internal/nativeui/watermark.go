package nativeui

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"bssvisuals/internal/appearance"
	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"golang.org/x/exp/shiny/materialdesign/icons"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/webp"
)

const watermarkRowHeight = 38

type watermarkBlock struct {
	kind, title        string
	icon               *widget.Icon
	selectBlock, add   widget.Clickable
	drag               gesture.Drag
	position, presence tween
	previewPresence    tween
	drawnY             float32
}

type libraryControl struct {
	item        watermarkLibraryImage
	image       widget.Image
	use, remove widget.Clickable
}

type imageImportResult struct {
	name, src string
	message   string
}

type watermarkEditor struct {
	connection                                                     WatermarkConnection
	chooseFile                                                     func() (string, error)
	invalidate                                                     func()
	importResult                                                   chan imageImportResult
	state                                                          appearance.Watermark
	active, picker, libraryOpen                                    bool
	selected, status                                               string
	blocks                                                         []watermarkBlock
	visible, glow, add, up, down, remove, library, upload, refresh widget.Clickable
	visibleMotion, glowMotion                                      tween
	pickerMotion                                                   tween
	rowsInitialized                                                bool
	text                                                           widget.Editor
	textDirty                                                      bool
	textDue                                                        time.Time
	libraryRefresh                                                 time.Time
	dragTarget                                                     int
	dragKind                                                       string
	dragOrigin, dragPointer, dragY                                 float32
	lastSticker                                                    string
	sticker                                                        widget.Image
	previewSticker                                                 widget.Image
	previewContentOrder                                            []string
	previewVisibility, previewEmpty                                tween
	images                                                         []*libraryControl
	pinned                                                         string
}

func newWatermarkEditor() watermarkEditor {
	return watermarkEditor{
		state:    appearance.Watermark{Visible: true, Text: appearance.WatermarkText, Blocks: appearance.DefaultBlocks(), Accent: appearance.AccentHoney, Scale: 100, Opacity: 100},
		selected: "text", dragTarget: -1,
		text: widget.Editor{SingleLine: true, Submit: true, MaxLen: 32},
		blocks: []watermarkBlock{
			{kind: "image", title: "Image", icon: newIcon(icons.ImagePhoto)},
			{kind: "text", title: "Text", icon: newIcon(icons.EditorTitle)},
			{kind: "session", title: "Session time", icon: newIcon(icons.ImageTimer)},
			{kind: "clock", title: "Local time", icon: newIcon(icons.ActionSchedule)},
		},
	}
}

func (e *watermarkEditor) block(kind string) *watermarkBlock {
	for i := range e.blocks {
		if e.blocks[i].kind == kind {
			return &e.blocks[i]
		}
	}
	return nil
}

func (e *watermarkEditor) sync() {
	if e.connection.Read != nil {
		state := e.connection.Read()
		if e.dragKind != "" && !slices.Equal(state.Blocks, e.state.Blocks) {
			e.dragKind = ""
			e.dragTarget = -1
		}
		if !e.textDirty && e.text.Text() != state.Text {
			e.text.SetText(state.Text)
		}
		e.state = state
	} else if e.text.Text() == "" && !e.textDirty {
		e.text.SetText(e.state.Text)
	}
	if !slices.Contains(e.state.Blocks, e.selected) {
		e.selected = ""
		if len(e.state.Blocks) > 0 {
			e.selected = e.state.Blocks[0]
		}
	}
	if e.lastSticker != e.state.Sticker {
		e.lastSticker = e.state.Sticker
		e.sticker = decodeWatermarkImage(e.state.Sticker)
	}
}

func decodeWatermarkImage(src string) widget.Image {
	_, encoded, ok := strings.Cut(src, ",")
	if !ok || !strings.HasPrefix(src, "data:image/") {
		return widget.Image{}
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return widget.Image{}
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || config.Width <= 0 || config.Height <= 0 || int64(config.Width)*int64(config.Height) > 16_000_000 {
		return widget.Image{}
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return widget.Image{}
	}
	// Миниатюра используется только в настройках, оригинал остаётся в библиотеке HUD.
	if max(config.Width, config.Height) > 128 {
		factor := 128 / float64(max(config.Width, config.Height))
		small := image.NewRGBA(image.Rect(0, 0, max(1, int(float64(config.Width)*factor)), max(1, int(float64(config.Height)*factor))))
		draw.ApproxBiLinear.Scale(small, small.Bounds(), img, img.Bounds(), draw.Src, nil)
		img = small
	}
	return widget.Image{Src: paint.NewImageOp(img), Fit: widget.Contain, Position: layout.Center}
}

func (e *watermarkEditor) change(change map[string]any) bool {
	var state appearance.Watermark
	if err := e.connection.request(http.MethodPut, "/api/watermark", change, &state); err != nil {
		e.status = err.Error()
		return false
	}
	e.status = ""
	e.state = state
	e.sync()
	return true
}

func (e *watermarkEditor) move(from, to int) {
	if from < 0 || to < 0 || from >= len(e.state.Blocks) || to >= len(e.state.Blocks) || from == to {
		return
	}
	blocks := slices.Clone(e.state.Blocks)
	kind := blocks[from]
	blocks = slices.Delete(blocks, from, from+1)
	blocks = slices.Insert(blocks, to, kind)
	if e.change(map[string]any{"blocks": blocks}) {
		e.selected = kind
	}
}

func (e *watermarkEditor) finishDrag(gtx layout.Context, commit bool) {
	if e.dragKind == "" {
		return
	}
	b := e.block(e.dragKind)
	if b != nil {
		// При отпускании анимация продолжается от положения под курсором.
		b.position.set(gtx, e.dragY, 0, "Linear")
		if commit {
			e.move(slices.Index(e.state.Blocks, e.dragKind), e.dragTarget)
		}
	}
	e.dragKind = ""
	e.dragTarget = -1
}

func (e *watermarkEditor) previewOrder() []string {
	order := e.state.Blocks
	from := slices.Index(order, e.dragKind)
	if from < 0 || e.dragTarget < 0 || e.dragTarget >= len(order) || from == e.dragTarget {
		return order
	}
	order = slices.Delete(slices.Clone(order), from, from+1)
	return slices.Insert(order, e.dragTarget, e.dragKind)
}

func (e *watermarkEditor) saveText() {
	if !e.textDirty {
		return
	}
	value := strings.TrimSpace(e.text.Text())
	e.textDirty = false
	if !e.state.Visible || value == "" {
		e.text.SetText(e.state.Text)
		return
	}
	if value != e.state.Text && !e.change(map[string]any{"text": value}) {
		e.text.SetText(e.state.Text)
	}
}

func (e *watermarkEditor) loadLibrary(method, path string, change any) {
	var result watermarkLibrary
	if method == http.MethodGet && e.connection.ReadLibrary != nil {
		snapshot := e.connection.ReadLibrary()
		result.Pinned = snapshot.Pinned
		for _, item := range snapshot.Images {
			result.Images = append(result.Images, watermarkLibraryImage{ID: item.ID, Name: item.Name, Src: item.Src})
		}
	} else {
		if err := e.connection.request(method, path, change, &result); err != nil {
			e.status = err.Error()
			return
		}
	}
	old := e.images
	e.images = make([]*libraryControl, 0, len(result.Images))
	for _, item := range result.Images {
		if index := slices.IndexFunc(old, func(c *libraryControl) bool { return c.item.ID == item.ID && c.item.Src == item.Src }); index >= 0 {
			old[index].item = item
			e.images = append(e.images, old[index])
		} else {
			e.images = append(e.images, &libraryControl{item: item, image: decodeWatermarkImage(item.Src)})
		}
	}
	e.pinned = result.Pinned
	e.status = ""
	e.sync()
}

func (e *watermarkEditor) importImage() {
	if e.chooseFile == nil || e.importResult != nil {
		return
	}
	// Модальный диалог Windows требует, чтобы цикл событий окна-владельца
	// продолжал обработку сообщений. Чтение файла тоже выполняем вне кадра Gio.
	choose, invalidate := e.chooseFile, e.invalidate
	done := make(chan imageImportResult, 1)
	e.importResult = done
	go func() {
		done <- readImageImport(choose)
		if invalidate != nil {
			invalidate()
		}
	}()
}

func readImageImport(choose func() (string, error)) imageImportResult {
	path, err := choose()
	if err != nil {
		return imageImportResult{message: err.Error()}
	}
	if path == "" {
		return imageImportResult{}
	}
	f, err := os.Open(path)
	if err != nil {
		return imageImportResult{message: "Could not read the image."}
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 512*1024+1))
	if err != nil || len(data) > 512*1024 {
		return imageImportResult{message: "Choose an image up to 512 KB."}
	}
	src := "data:" + http.DetectContentType(data) + ";base64," + base64.StdEncoding.EncodeToString(data)
	return imageImportResult{name: filepath.Base(path), src: src}
}

func (e *watermarkEditor) pollImageImport() {
	select {
	case result := <-e.importResult:
		e.importResult = nil
		if result.message != "" {
			e.status = result.message
		} else if result.src != "" {
			e.loadLibrary(http.MethodPut, "/api/library", map[string]any{"name": result.name, "src": result.src})
		}
	default:
	}
}

func (s *shell) updateWatermark(gtx layout.Context) {
	e := &s.watermarkUI
	e.sync()
	if !e.active {
		e.active = true
		if e.libraryOpen && e.connection.URL != "" {
			e.loadLibrary(http.MethodGet, "/api/library", nil)
		}
	}
	for {
		event, ok := e.text.Update(gtx)
		if !ok {
			break
		}
		if !e.state.Visible {
			e.textDirty = false
			e.text.SetText(e.state.Text)
			continue
		}
		switch event.(type) {
		case widget.ChangeEvent:
			e.textDirty = e.text.Text() != e.state.Text
			e.textDue = gtx.Now.Add(250 * time.Millisecond)
		case widget.SubmitEvent:
			e.saveText()
		}
	}
	if e.textDirty {
		if !gtx.Now.Before(e.textDue) {
			e.saveText()
		} else {
			gtx.Execute(op.InvalidateCmd{At: e.textDue})
		}
	}
	editable := e.state.Visible
	if e.visible.Clicked(gtx) {
		e.saveText()
		e.change(map[string]any{"visible": !e.state.Visible})
	}
	editable = editable && e.state.Visible
	if !e.state.Visible {
		e.picker = false
		e.finishDrag(gtx, false)
	}
	if e.glow.Clicked(gtx) && editable {
		e.change(map[string]any{"glow": !e.state.Glow})
	}
	if e.add.Clicked(gtx) && editable {
		if len(e.state.Blocks) < len(e.blocks) {
			e.picker = !e.picker
		}
	}
	for i := range e.blocks {
		b := &e.blocks[i]
		if b.selectBlock.Clicked(gtx) && editable {
			e.saveText()
			e.selected = b.kind
			if b.kind == "image" && !e.libraryOpen {
				e.libraryOpen = true
				e.loadLibrary(http.MethodGet, "/api/library", nil)
			}
		}
		if b.add.Clicked(gtx) && editable && !slices.Contains(e.state.Blocks, b.kind) {
			blocks := append(slices.Clone(e.state.Blocks), b.kind)
			if e.change(map[string]any{"blocks": blocks}) {
				e.selected = b.kind
				e.picker = false
			}
		}
		for {
			ev, ok := b.drag.Update(gtx.Metric, gtx.Source, gesture.Vertical)
			if !ok {
				break
			}
			from := slices.Index(e.state.Blocks, b.kind)
			if !editable || from < 0 {
				continue
			}
			switch ev.Kind {
			case pointer.Press:
				e.picker = false
				e.dragKind = b.kind
				e.dragOrigin = b.drawnY
				e.dragY = b.drawnY
				e.dragPointer = ev.Position.Y
				e.selected = b.kind
				e.dragTarget = from
			case pointer.Drag:
				if e.dragKind == b.kind {
					step := float32(gtx.Dp(watermarkRowHeight))
					e.dragY = max(0, min(float32(len(e.state.Blocks)-1)*step, e.dragOrigin+ev.Position.Y-e.dragPointer))
					e.dragTarget = max(0, min(len(e.state.Blocks)-1, int(math.Round(float64(e.dragY/step)))))
				}
			case pointer.Release:
				if e.dragKind == b.kind {
					e.finishDrag(gtx, true)
				}
			case pointer.Cancel:
				if e.dragKind == b.kind {
					e.finishDrag(gtx, false)
				}
			}
		}
	}
	index := slices.Index(e.state.Blocks, e.selected)
	if e.up.Clicked(gtx) && editable {
		e.move(index, index-1)
	}
	if e.down.Clicked(gtx) && editable {
		e.move(index, index+1)
	}
	if e.remove.Clicked(gtx) && editable && index >= 0 {
		e.saveText()
		blocks := slices.Delete(slices.Clone(e.state.Blocks), index, index+1)
		if blocks == nil {
			blocks = []string{}
		}
		e.change(map[string]any{"blocks": blocks})
	}
	if e.library.Clicked(gtx) {
		e.libraryOpen = !e.libraryOpen
		if e.libraryOpen {
			e.loadLibrary(http.MethodGet, "/api/library", nil)
		}
	}
	if e.refresh.Clicked(gtx) {
		e.loadLibrary(http.MethodGet, "/api/library", nil)
	}
	if e.upload.Clicked(gtx) {
		e.importImage()
	}
	for i := range e.images {
		item := e.images[i]
		if item.use.Clicked(gtx) && editable {
			e.loadLibrary(http.MethodPut, "/api/library", map[string]any{"id": item.item.ID, "pin": true})
			break
		}
		if item.remove.Clicked(gtx) {
			e.loadLibrary(http.MethodDelete, "/api/library?id="+url.QueryEscape(item.item.ID), nil)
			break
		}
	}
	if e.libraryOpen && e.connection.URL != "" && !gtx.Now.IsZero() && !gtx.Now.Before(e.libraryRefresh) {
		// При возврате из WebUI библиотека подтягивает изменения. Объекты кнопок
		// сохраняются для тех же изображений, в том числе во время клика.
		e.libraryRefresh = gtx.Now.Add(3 * time.Second)
		if e.status == "" {
			e.loadLibrary(http.MethodGet, "/api/library", nil)
		}
	}
	if !gtx.Now.IsZero() {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(time.Second)})
	}
}

func previewBlockText(kind, text string, started int64, now time.Time) string {
	switch kind {
	case "clock":
		return now.Format("15:04")
	case "session":
		if started <= 0 {
			return "0:00"
		}
		seconds := max(int64(0), now.UnixMilli()-started) / 1000
		if seconds >= 3600 {
			return fmt.Sprintf("%d:%02d", seconds/3600, seconds/60%60)
		}
		return fmt.Sprintf("%d:%02d", seconds/60, seconds%60)
	default:
		return text
	}
}
