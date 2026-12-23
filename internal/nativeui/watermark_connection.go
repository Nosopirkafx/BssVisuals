package nativeui

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"bssvisuals/internal/appearance"
	"bssvisuals/internal/webui"
)

// WatermarkConnection использует действующий локальный API для всех изменений.
// Так WebUI и Gio разделяют проверку, сохранение и уведомления HUD.
type WatermarkConnection struct {
	Read        func() appearance.Watermark
	ReadLibrary func() webui.LibrarySnapshot
	URL         string
}

type watermarkLibraryImage struct {
	ID, Name, Src string
}

type watermarkLibrary struct {
	Images []watermarkLibraryImage
	Pinned string
}

var nativeSettingsClient = &http.Client{Timeout: 3 * time.Second, Transport: &http.Transport{},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (c WatermarkConnection) request(method, path string, change any, result any) error {
	if c.URL == "" {
		return fmt.Errorf("Settings are unavailable")
	}
	var body io.Reader
	if change != nil {
		data, err := json.Marshal(change)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, c.URL+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Origin", c.URL)
	req.Header.Set("Content-Type", "application/json")
	response, err := nativeSettingsClient.Do(req)
	if err != nil {
		return fmt.Errorf("Could not connect to settings: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		message, _ := io.ReadAll(io.LimitReader(response.Body, 4096))
		return fmt.Errorf("%s", strings.TrimSpace(string(message)))
	}
	return json.NewDecoder(response.Body).Decode(result)
}
