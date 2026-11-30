package webui

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func (s *Session) registerProfiles(mux *http.ServeMux, updates chan<- struct{}, openFolder func(string) bool) {
	folder := filepath.Dir(s.profilePath())
	mux.HandleFunc("GET /api/profiles", func(w http.ResponseWriter, r *http.Request) {
		if s.configDir == "" {
			http.Error(w, "Profiles folder is unavailable.", http.StatusServiceUnavailable)
			return
		}
		files, err := os.ReadDir(folder)
		if err != nil {
			http.Error(w, "Could not read the profiles folder.", http.StatusInternalServerError)
			return
		}
		names := []string{}
		for _, file := range files {
			if file.Type().IsRegular() && strings.EqualFold(filepath.Ext(file.Name()), ".json") {
				names = append(names, file.Name())
			}
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(names)
	})
	mux.HandleFunc("POST /api/profiles/open", func(w http.ResponseWriter, r *http.Request) {
		if s.configDir == "" || openFolder == nil {
			http.Error(w, "Profiles folder is unavailable.", http.StatusServiceUnavailable)
			return
		}
		if err := os.MkdirAll(folder, 0700); err != nil || !openFolder(folder) {
			http.Error(w, "Could not open the profiles folder.", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("POST /api/profiles/load", func(w http.ResponseWriter, r *http.Request) {
		if s.configDir == "" {
			http.Error(w, "Profiles folder is unavailable.", http.StatusServiceUnavailable)
			return
		}
		var request struct {
			Name string `json:"name"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
		if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF ||
			strings.ContainsAny(request.Name, "/\\:") || !strings.EqualFold(filepath.Ext(request.Name), ".json") {
			http.Error(w, "Choose a JSON profile.", http.StatusBadRequest)
			return
		}
		path := filepath.Join(folder, request.Name)
		info, err := os.Lstat(path)
		if err != nil || !info.Mode().IsRegular() || info.Size() > 64<<10 {
			http.Error(w, "Profile file is missing or invalid.", http.StatusBadRequest)
			return
		}
		data, err := os.ReadFile(path)
		if err != nil {
			http.Error(w, "Could not read the profile.", http.StatusInternalServerError)
			return
		}
		config, err := decodeConfig(data)
		if err != nil {
			http.Error(w, "This file is not a supported BSS Visuals profile.", http.StatusBadRequest)
			return
		}
		s.mu.Lock()
		previous := s.watermark
		s.applyAppearance(config)
		if err := s.saveConfig(); err != nil {
			s.watermark = previous
			s.mu.Unlock()
			writeConfigError(w, err)
			return
		}
		state := s.watermark
		s.mu.Unlock()
		select {
		case updates <- struct{}{}:
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(state)
	})
}
