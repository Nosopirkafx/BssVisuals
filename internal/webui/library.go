package webui

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"slices"
	"sort"
	"strings"
)

const (
	maxImageBytes    = 512 << 10
	maxLibraryImages = 16
)

func supportedImage(mime string) bool {
	return mime == "image/png" || mime == "image/jpeg" || mime == "image/webp" || mime == "image/gif"
}

type libraryImage struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Src     string `json:"src"`
	Enabled bool   `json:"enabled"`
}

func (s *Session) registerLibrary(mux *http.ServeMux, builtins map[string]string, updates chan<- struct{}) {
	for name, src := range builtins {
		s.images = append(s.images, libraryImage{ID: name, Name: name, Src: src, Enabled: true})
	}
	sort.Slice(s.images, func(i, j int) bool { return s.images[i].Name < s.images[j].Name })
	if err := s.loadConfig(); err != nil {
		fmt.Printf("  [webui] configuration unavailable, changes apply to this session: %v\n", err)
		s.configDir = ""
	}
	s.chooseSticker()
	mux.HandleFunc("GET /api/library", func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.writeLibrary(w)
	})
	mux.HandleFunc("PUT /api/library", func(w http.ResponseWriter, r *http.Request) {
		var change struct {
			ID      string `json:"id"`
			Enabled *bool  `json:"enabled"`
			Pin     *bool  `json:"pin"`
			Name    string `json:"name"`
			Src     string `json:"src"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 750<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&change) != nil || decoder.Decode(new(any)) != io.EOF {
			http.Error(w, "Invalid image or library setting", http.StatusBadRequest)
			return
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		previousImages, previousPinned, previousSticker, previousID :=
			slices.Clone(s.images), s.pinnedImage, s.watermark.Sticker, s.nextImageID
		var uploadedPath string
		switch {
		case change.Src != "" && change.ID == "" && change.Enabled == nil && change.Pin == nil:
			header, encoded, _ := strings.Cut(change.Src, ",")
			data, err := base64.StdEncoding.DecodeString(encoded)
			mime := http.DetectContentType(data)
			name := strings.TrimSpace(change.Name)
			if err != nil || len(data) > maxImageBytes || len(s.images) >= maxLibraryImages || name == "" || len(name) > 160 ||
				header != "data:"+mime+";base64" || !supportedImage(mime) {
				http.Error(w, "Choose a PNG, JPEG, WebP or GIF up to 512 KB. The library holds up to 16 images.", http.StatusBadRequest)
				return
			}
			id := fmt.Sprintf("custom-%d", s.nextImageID+1)
			if s.configDir != "" {
				uploadedPath = s.imagePath(id)
				if err := writeConfigFile(uploadedPath, data); err != nil {
					writeConfigError(w, err)
					return
				}
			}
			s.nextImageID++
			s.images = append(s.images, libraryImage{ID: id, Name: name, Src: change.Src, Enabled: true})
		case change.Src == "" && change.Pin != nil && !*change.Pin && change.Enabled == nil:
			s.pinnedImage = ""
			s.watermark.Sticker = ""
		case change.Src == "" && (change.Enabled != nil || change.Pin != nil):
			found := false
			for i := range s.images {
				item := &s.images[i]
				if item.ID != change.ID {
					continue
				}
				found = true
				if change.Enabled != nil {
					item.Enabled = *change.Enabled
				}
				if change.Pin != nil && *change.Pin {
					item.Enabled = true
					s.pinnedImage = item.ID
				}
				if !item.Enabled && s.pinnedImage == item.ID {
					s.pinnedImage = ""
				}
				break
			}
			if !found {
				http.Error(w, "Image not found", http.StatusNotFound)
				return
			}
		default:
			http.Error(w, "Invalid library setting", http.StatusBadRequest)
			return
		}
		s.chooseSticker()
		if err := s.saveConfig(); err != nil {
			s.images, s.pinnedImage, s.watermark.Sticker, s.nextImageID = previousImages, previousPinned, previousSticker, previousID
			if uploadedPath != "" {
				os.Remove(uploadedPath)
			}
			writeConfigError(w, err)
			return
		}
		select {
		case updates <- struct{}{}:
		default:
		}
		s.writeLibrary(w)
	})
	mux.HandleFunc("DELETE /api/library", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		s.mu.Lock()
		defer s.mu.Unlock()
		index := slices.IndexFunc(s.images, func(item libraryImage) bool { return item.ID == id })
		if index < 0 {
			http.Error(w, "Image not found", http.StatusNotFound)
			return
		}
		previousImages, previousPinned, previousSticker := slices.Clone(s.images), s.pinnedImage, s.watermark.Sticker
		if s.pinnedImage == id {
			s.pinnedImage = ""
		}
		s.images = slices.Delete(s.images, index, index+1)
		if len(s.images) == 0 {
			s.watermark.Sticker = ""
		}
		s.chooseSticker()
		if err := s.saveConfig(); err != nil {
			s.images, s.pinnedImage, s.watermark.Sticker = previousImages, previousPinned, previousSticker
			writeConfigError(w, err)
			return
		}
		if s.configDir != "" && strings.HasPrefix(id, "custom-") {
			if err := os.Remove(s.imagePath(id)); err != nil && !os.IsNotExist(err) {
				fmt.Printf("  [webui] could not remove library file: %v\n", err)
			}
		}
		select {
		case updates <- struct{}{}:
		default:
		}
		s.writeLibrary(w)
	})
}

func (s *Session) chooseSticker() {
	if len(s.images) == 0 {
		return
	}
	var enabled []string
	for _, item := range s.images {
		if !item.Enabled {
			continue
		}
		if s.pinnedImage == item.ID {
			s.watermark.Sticker = item.Src
			return
		}
		if s.pinnedImage == "" && s.watermark.Sticker == item.Src {
			return
		}
		enabled = append(enabled, item.Src)
	}
	s.watermark.Sticker = ""
	if len(enabled) != 0 {
		s.watermark.Sticker = enabled[rand.Intn(len(enabled))]
	}
}

func (s *Session) writeLibrary(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(struct {
		Images  []libraryImage `json:"images"`
		Pinned  string         `json:"pinned"`
		Sticker string         `json:"sticker"`
	}{s.images, s.pinnedImage, s.watermark.Sticker})
}
