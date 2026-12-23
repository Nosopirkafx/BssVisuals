package webui

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
)

func validUsageFeature(feature string) bool {
	switch feature {
	case "visuals/watermark", "visuals/buffs", "visuals/hud", "tools/crafting", "visuals/general", "config":
		return true
	default:
		return false
	}
}

func (s *Session) loadUsage() {
	s.usage = make(map[string]uint64)
	if s.configDir == "" {
		return
	}
	data, err := os.ReadFile(filepath.Join(s.configDir, "Usage.json"))
	if os.IsNotExist(err) {
		return
	}
	var saved map[string]uint64
	if err != nil || json.Unmarshal(data, &saved) != nil {
		fmt.Println("  [webui] could not read feature usage")
		return
	}
	for feature, count := range saved {
		if validUsageFeature(feature) {
			s.usage[feature] = count
		}
	}
}

// UsageCounts возвращает снимок локальных счётчиков для Overview.
func (s *Session) UsageCounts() map[string]uint64 {
	s.usageMu.Lock()
	defer s.usageMu.Unlock()
	return maps.Clone(s.usage)
}

// RecordFeatureUse записывает только количество открытий известных функций.
func (s *Session) RecordFeatureUse(feature string) error {
	if !validUsageFeature(feature) {
		return fmt.Errorf("unknown feature")
	}
	s.usageMu.Lock()
	defer s.usageMu.Unlock()
	if s.usage[feature] < ^uint64(0) {
		s.usage[feature]++
	}
	if s.configDir == "" {
		return nil
	}
	data, err := json.MarshalIndent(s.usage, "", "  ")
	if err != nil {
		return err
	}
	return writeConfigFile(filepath.Join(s.configDir, "Usage.json"), data)
}

func (s *Session) registerUsage(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/usage", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Feature string `json:"feature"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF || !validUsageFeature(request.Feature) {
			http.Error(w, "Invalid feature.", http.StatusBadRequest)
			return
		}
		if err := s.RecordFeatureUse(request.Feature); err != nil {
			writeConfigError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
