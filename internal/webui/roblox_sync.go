package webui

import (
	"encoding/json"
	"io"
	"net/http"

	"bssvisuals/internal/appearance"
)

func (s *Session) SetRobloxSync(read func() appearance.RobloxSyncState, set func(bool) error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.readRobloxSync, s.setRobloxSync = read, set
}

func (s *Session) registerRobloxSync(mux *http.ServeMux) {
	write := func(w http.ResponseWriter) {
		s.mu.Lock()
		read := s.readRobloxSync
		s.mu.Unlock()
		state := appearance.RobloxSyncState{Status: appearance.SyncNotDetected}
		if read != nil {
			state = read()
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(state)
	}
	mux.HandleFunc("GET /api/roblox-sync", func(w http.ResponseWriter, _ *http.Request) { write(w) })
	mux.HandleFunc("PUT /api/roblox-sync", func(w http.ResponseWriter, r *http.Request) {
		var change struct {
			Enabled *bool `json:"enabled"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 128))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&change) != nil || decoder.Decode(new(any)) != io.EOF || change.Enabled == nil {
			http.Error(w, "Invalid Roblox Sync setting.", http.StatusBadRequest)
			return
		}
		s.mu.Lock()
		set := s.setRobloxSync
		s.mu.Unlock()
		if set == nil {
			http.Error(w, "Roblox Sync is unavailable.", http.StatusServiceUnavailable)
			return
		}
		if err := set(*change.Enabled); err != nil {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		write(w)
	})
}
