package webui

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

func (s *Session) registerProfiles(mux *http.ServeMux, updates chan<- struct{}, openFolder func(string) bool) {
	folder := s.profilesDir()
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
			if file.Type().IsRegular() && validProfileName(file.Name()) {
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
		request, ok := readProfileRequest(w, r)
		if !ok {
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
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
		previous, previousPin, previousProfile := s.watermark, s.pinnedImage, s.activeProfile
		s.applyAppearance(config)
		s.pinnedImage = config.Pinned
		s.chooseSticker()
		s.activeProfile = request.Name
		if err := s.saveConfig(); err != nil {
			s.watermark, s.pinnedImage, s.activeProfile = previous, previousPin, previousProfile
			writeConfigError(w, err)
			return
		}
		state := s.watermark
		select {
		case updates <- struct{}{}:
		default:
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(state)
	})
	for _, action := range []string{"create", "save", "rename", "delete"} {
		mux.HandleFunc("POST /api/profiles/"+action, func(w http.ResponseWriter, r *http.Request) {
			if s.configDir == "" {
				http.Error(w, "Profiles folder is unavailable.", http.StatusServiceUnavailable)
				return
			}
			request, ok := readProfileRequest(w, r)
			if !ok {
				return
			}
			s.mu.Lock()
			defer s.mu.Unlock()
			path := filepath.Join(folder, request.Name)
			info, err := os.Lstat(path)
			if action == "create" {
				if err == nil {
					http.Error(w, "A profile with this name already exists.", http.StatusConflict)
					return
				}
				if !os.IsNotExist(err) {
					writeConfigError(w, err)
					return
				}
			} else if err != nil || !info.Mode().IsRegular() {
				http.Error(w, "Profile file is missing or invalid.", http.StatusNotFound)
				return
			}
			switch action {
			case "create", "save":
				err = s.saveProfile(path)
			case "delete":
				err = os.Remove(path)
			case "rename":
				if !validProfileName(request.NewName) {
					http.Error(w, "Choose a valid profile name.", http.StatusBadRequest)
					return
				}
				destination := filepath.Join(folder, request.NewName)
				target, statErr := os.Lstat(destination)
				if statErr == nil && !(strings.EqualFold(path, destination) && os.SameFile(info, target)) {
					http.Error(w, "A profile with this name already exists.", http.StatusConflict)
					return
				}
				if statErr != nil && !os.IsNotExist(statErr) {
					writeConfigError(w, statErr)
					return
				}
				err = os.Rename(path, destination)
			}
			if err != nil {
				writeConfigError(w, err)
				return
			}
			previousProfile := s.activeProfile
			switch action {
			case "create", "save":
				s.activeProfile = request.Name
			case "delete":
				if strings.EqualFold(s.activeProfile, request.Name) {
					s.activeProfile = ""
				}
			case "rename":
				if strings.EqualFold(s.activeProfile, request.Name) {
					s.activeProfile = request.NewName
				}
			}
			if previousProfile != s.activeProfile {
				if err := s.saveConfig(); err != nil {
					writeConfigError(w, err)
					return
				}
			}
			w.WriteHeader(http.StatusNoContent)
		})
	}
}

type profileRequest struct {
	Name    string `json:"name"`
	NewName string `json:"newName"`
}

func readProfileRequest(w http.ResponseWriter, r *http.Request) (profileRequest, bool) {
	var request profileRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF || !validProfileName(request.Name) {
		http.Error(w, "Choose a valid BSSV profile name.", http.StatusBadRequest)
		return request, false
	}
	return request, true
}

func validProfileName(name string) bool {
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	if !strings.EqualFold(ext, profileExtension) || base == "" || len(name) > 120 ||
		strings.TrimSpace(base) != base || strings.HasPrefix(base, ".") || strings.HasSuffix(base, ".") ||
		strings.ContainsAny(base, `<>:"/\|?*`) || strings.IndexFunc(base, unicode.IsControl) >= 0 {
		return false
	}
	reserved, _, _ := strings.Cut(strings.ToUpper(base), ".")
	switch reserved {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return false
	}
	return !(len(reserved) == 4 && (strings.HasPrefix(reserved, "COM") || strings.HasPrefix(reserved, "LPT")) &&
		reserved[3] >= '0' && reserved[3] <= '9')
}
