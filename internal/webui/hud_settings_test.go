package webui

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHUDScaleOpacity(t *testing.T) {
	configDir := t.TempDir()
	session, err := Start("", nil, 58, nil, nil, configDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	client := &http.Client{Timeout: time.Second}
	request := func(method, path, body string) *http.Response {
		t.Helper()
		req, err := http.NewRequest(method, session.URL()+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Origin", session.URL())
		req.Header.Set("Content-Type", "application/json")
		resp, err := client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { resp.Body.Close() })
		return resp
	}

	if state := session.Watermark(); state.Opacity != 100 || state.BuffScale != 100 || state.BuffOpacity != 100 {
		t.Fatalf("default size and opacity: %+v", state)
	}
	response := request(http.MethodGet, "/api/hud-layout", "")
	var layout struct {
		BuffWidth, BuffRowHeight, BuffBaseScale int
	}
	if response.StatusCode != http.StatusOK || json.NewDecoder(response.Body).Decode(&layout) != nil ||
		layout.BuffWidth != 172 || layout.BuffRowHeight != 30 || layout.BuffBaseScale != 110 {
		t.Fatalf("unexpected buff panel preview geometry: %+v", layout)
	}
	for _, body := range []string{`{"opacity":101}`, `{"buffOpacity":-1}`, `{"buffScale":74}`, `{"buffScale":151}`} {
		if resp := request(http.MethodPut, "/api/watermark", body); resp.StatusCode != http.StatusBadRequest {
			t.Fatalf("accepted invalid settings %s: %d", body, resp.StatusCode)
		}
	}
	if resp := request(http.MethodPut, "/api/watermark", `{"opacity":0,"buffScale":137,"buffOpacity":45,"watermarkPosition":{"custom":true,"x":834,"y":150,"centerX":true}}`); resp.StatusCode != http.StatusOK {
		t.Fatalf("valid size and opacity rejected: %d", resp.StatusCode)
	}
	data, err := os.ReadFile(filepath.Join(configDir, "Current.json"))
	if err != nil {
		t.Fatal(err)
	}
	var persisted map[string]any
	if err := json.Unmarshal(data, &persisted); err != nil {
		t.Fatal(err)
	}
	if persisted["opacity"] != float64(0) || persisted["buffScale"] != float64(137) || persisted["buffOpacity"] != float64(45) {
		t.Fatalf("size and opacity not saved: %s", data)
	}
	session.Close()
	session, err = Start("", nil, 58, nil, nil, configDir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer session.Close()
	if state := session.Watermark(); state.Opacity != 0 || state.BuffScale != 137 || state.BuffOpacity != 45 || !state.WatermarkPosition.CenterX {
		t.Fatalf("size and opacity not restored: %+v", state)
	}

	delete(persisted, "opacity")
	delete(persisted, "buffScale")
	delete(persisted, "buffOpacity")
	legacyData, err := json.Marshal(persisted)
	if err != nil {
		t.Fatal(err)
	}
	oldConfig, err := decodeConfig(legacyData)
	if err != nil {
		t.Fatal(err)
	}
	if oldConfig.Opacity != 100 || oldConfig.BuffScale != 100 || oldConfig.BuffOpacity != 100 {
		t.Fatalf("legacy config migration: %+v", oldConfig)
	}
	persisted["blocks"] = []string{"latency"}
	legacyData, err = json.Marshal(persisted)
	if err != nil {
		t.Fatal(err)
	}
	oldConfig, err = decodeConfig(legacyData)
	if err != nil || oldConfig.Blocks == nil || len(oldConfig.Blocks) != 0 {
		t.Fatalf("legacy profile with only removed block: blocks=%v err=%v", oldConfig.Blocks, err)
	}
	// До появления BuffPanel режим усилений хранился отдельным флагом.
	persisted["buffPanel"] = map[string]any{"mode": ""}
	persisted["boostMode"] = true
	legacyData, err = json.Marshal(persisted)
	if err != nil {
		t.Fatal(err)
	}
	oldConfig, err = decodeConfig(legacyData)
	if err != nil || oldConfig.BuffPanel.Mode != "dynamic" || !oldConfig.BuffPanel.Enabled ||
		!oldConfig.BuffPanel.RedBoost || !oldConfig.BuffPanel.Focus || !oldConfig.BuffPanel.Precision || oldConfig.BoostMode {
		t.Fatalf("legacy boost mode migration: %+v err=%v", oldConfig, err)
	}

	if resp := request(http.MethodGet, "/buff-icons/red_boost_icon.png", ""); resp.StatusCode != http.StatusOK || resp.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("buff icon unavailable: %d %s", resp.StatusCode, resp.Header.Get("Content-Type"))
	}
	if resp := request(http.MethodGet, "/buff-icons/unknown.png", ""); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("unknown buff icon not rejected: %d", resp.StatusCode)
	}
}
