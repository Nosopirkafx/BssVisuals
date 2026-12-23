package webui

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"bssvisuals/internal/appearance"
)

const (
	profileExtension   = ".bssv"
	currentConfigName  = "Current" + profileExtension
	defaultProfileName = "Default" + profileExtension
)

// PrepareConfigDir создаёт папки данных даже при запуске без открытой игры.
func PrepareConfigDir(dir string) error {
	if err := os.MkdirAll(filepath.Join(dir, "library"), 0700); err != nil {
		return err
	}
	return os.MkdirAll(filepath.Join(dir, "Profiles"), 0700)
}

type savedImage struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Поле mode остаётся только в формате профиля для загрузки старых конфигов
// и возможности отката к предыдущей сборке.
type savedBuffPanel struct {
	appearance.BuffPanelSettings
	Mode string `json:"mode"`
}

type savedConfig struct {
	BuffPanel         savedBuffPanel         `json:"buffPanel"`
	WatermarkPosition appearance.HUDPosition `json:"watermarkPosition"`
	BuffPosition      appearance.HUDPosition `json:"buffPosition"`
	Version           int                    `json:"version"`
	Text              string                 `json:"text"`
	Top               int32                  `json:"top"`
	Bottom            bool                   `json:"bottom"`
	Scale             int                    `json:"scale"`
	Opacity           int                    `json:"opacity"`
	BuffScale         int                    `json:"buffScale"`
	BuffOpacity       int                    `json:"buffOpacity"`
	Font              string                 `json:"font"`
	BSSStyle          bool                   `json:"bssStyle"`
	Accent            string                 `json:"accent"`
	Glow              bool                   `json:"glow"`
	BoostMode         bool                   `json:"boostMode,omitempty"`
	Precision         bool                   `json:"precision,omitempty"`
	Blocks            []string               `json:"blocks"`
	Images            []savedImage           `json:"images,omitempty"`
	Pinned            string                 `json:"pinned"`
	NextID            int                    `json:"nextImageId,omitempty"`
	ActiveProfile     string                 `json:"activeProfile,omitempty"`
}

func (s *Session) loadConfig() error {
	if s.configDir == "" {
		return nil
	}
	if err := PrepareConfigDir(s.configDir); err != nil {
		return err
	}
	if err := s.migrateLegacyConfigs(); err != nil {
		return err
	}
	data, err := os.ReadFile(s.currentPath())
	migrate := errors.Is(err, os.ErrNotExist)
	if migrate {
		data, err = os.ReadFile(filepath.Join(s.profilesDir(), defaultProfileName))
	}
	if errors.Is(err, os.ErrNotExist) {
		if err := s.loadLibraryIndex(savedConfig{}); err != nil {
			return err
		}
		s.chooseSticker()
		if err := s.saveProfile(filepath.Join(s.profilesDir(), defaultProfileName)); err != nil {
			return err
		}
		s.activeProfile = defaultProfileName
		return s.saveConfig()
	}
	if err != nil {
		return err
	}
	config, err := decodeConfig(data)
	if err != nil {
		return err
	}

	if err := s.loadLibraryIndex(config); err != nil {
		return err
	}
	s.pinnedImage = config.Pinned
	s.applyAppearance(config)
	s.chooseSticker()
	if migrate {
		s.activeProfile = defaultProfileName
	} else if validProfileName(config.ActiveProfile) {
		s.activeProfile = config.ActiveProfile
	}
	if migrate || config.Images != nil || config.NextID != 0 || s.pinnedImage != config.Pinned || s.activeProfile != config.ActiveProfile {
		return s.saveConfig()
	}
	return nil
}

type libraryIndex struct {
	Images []savedImage `json:"images"`
	NextID int          `json:"nextImageId"`
}

func (s *Session) libraryIndexPath() string {
	return filepath.Join(s.configDir, "library", "index.json")
}

func (s *Session) loadLibraryIndex(legacy savedConfig) error {
	data, err := os.ReadFile(s.libraryIndexPath())
	migrate := errors.Is(err, os.ErrNotExist)
	var index libraryIndex
	if migrate {
		index = libraryIndex{Images: legacy.Images, NextID: legacy.NextID}
		if index.Images == nil {
			return s.saveLibraryIndex()
		}
	} else if err != nil {
		return err
	} else if err := json.Unmarshal(data, &index); err != nil {
		return err
	} else if index.Images == nil || index.NextID < 0 {
		return errors.New("invalid image library index")
	}

	builtins := make(map[string]libraryImage, len(s.images))
	for _, item := range s.images {
		builtins[item.ID] = item
	}
	s.images = nil
	s.nextImageID = max(0, index.NextID)
	seen := make(map[string]bool)
	for _, item := range index.Images {
		if seen[item.ID] || len(s.images) >= maxLibraryImages {
			continue
		}
		seen[item.ID] = true
		if builtin, ok := builtins[item.ID]; ok {
			s.images = append(s.images, builtin)
			continue
		}
		id, err := strconv.Atoi(strings.TrimPrefix(item.ID, "custom-"))
		if err != nil || id < 1 || item.ID != fmt.Sprintf("custom-%d", id) {
			continue
		}
		s.nextImageID = max(s.nextImageID, id)
		image, err := os.ReadFile(s.imagePath(item.ID))
		if err != nil || len(image) > maxImageBytes || !supportedImage(http.DetectContentType(image)) {
			continue
		}
		src := "data:" + http.DetectContentType(image) + ";base64," + base64.StdEncoding.EncodeToString(image)
		s.images = append(s.images, libraryImage{ID: item.ID, Name: item.Name, Src: src})
	}
	if migrate {
		return s.saveLibraryIndex()
	}
	return nil
}

func (s *Session) saveLibraryIndex() error {
	if s.configDir == "" {
		return nil
	}
	index := libraryIndex{Images: make([]savedImage, 0, len(s.images)), NextID: s.nextImageID}
	for _, item := range s.images {
		index.Images = append(index.Images, savedImage{ID: item.ID, Name: item.Name})
	}
	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return err
	}
	return writeConfigFile(s.libraryIndexPath(), data)
}

func decodeConfig(data []byte) (savedConfig, error) {
	config := savedConfig{Scale: 100, Opacity: 100, BuffScale: 100, BuffOpacity: 100}
	if err := json.Unmarshal(data, &config); err != nil {
		return config, err
	}
	// Старые профили могли содержать удалённый блок задержки.
	config.Blocks = slices.DeleteFunc(config.Blocks, func(kind string) bool { return kind == "latency" })
	switch config.BuffPanel.Mode {
	case "":
		config.BuffPanel.BuffPanelSettings = appearance.BuffPanelSettings{
			Enabled: config.BoostMode || config.Precision, RedBoost: config.BoostMode,
			Focus: config.BoostMode, Precision: true,
		}
	case "dynamic", "checklist":
		// Сохраняем выбранные баффы и настройки стаков из старого режима.
	default:
		return config, errors.New("invalid or unsupported configuration")
	}
	config.BuffPanel.Mode = "dynamic"
	config.BoostMode, config.Precision = false, false
	if config.Version != 1 || config.Blocks == nil ||
		!validBlocks(config.Blocks) || !validWatermarkText(config.Text) ||
		!config.WatermarkPosition.Valid() || !config.BuffPosition.Valid() || !appearance.ValidWatermarkScale(config.Scale) ||
		!appearance.ValidWatermarkScale(config.BuffScale) || !appearance.ValidOpacity(config.Opacity) || !appearance.ValidOpacity(config.BuffOpacity) ||
		!appearance.ValidFont(config.Font) || !validAccent(config.Accent) {
		return config, errors.New("invalid or unsupported configuration")
	}
	return config, nil
}

func (s *Session) applyAppearance(config savedConfig) {
	s.watermark.Text = config.Text
	s.watermark.Top = config.Top
	s.watermark.Bottom = config.Bottom
	s.watermark.WatermarkPosition = config.WatermarkPosition
	s.watermark.BuffPosition = config.BuffPosition
	s.watermark.Scale = config.Scale
	s.watermark.Opacity = config.Opacity
	s.watermark.BuffScale = config.BuffScale
	s.watermark.BuffOpacity = config.BuffOpacity
	s.watermark.Font = config.Font
	s.watermark.BSSStyle = config.BSSStyle
	s.watermark.Accent = config.Accent
	s.watermark.Glow = config.Glow
	s.watermark.BuffPanel = config.BuffPanel.BuffPanelSettings
	s.watermark.Blocks = config.Blocks
}

func (s *Session) saveConfig() error {
	if s.configDir == "" {
		return nil
	}
	return s.saveProfile(s.currentPath())
}

func (s *Session) saveProfile(path string) error {
	config := s.snapshotConfig()
	if path == s.currentPath() {
		config.ActiveProfile = s.activeProfile
	}
	data, err := json.MarshalIndent(config, "", "  ")
	if err != nil {
		return err
	}
	return writeConfigFile(path, data)
}

func (s *Session) snapshotConfig() savedConfig {
	state := s.watermark
	return savedConfig{
		Version: 1, WatermarkPosition: state.WatermarkPosition, BuffPosition: state.BuffPosition, Text: state.Text, Top: state.Top, Bottom: state.Bottom, Scale: state.Scale, Font: state.Font,
		Opacity: state.Opacity, BuffScale: state.BuffScale, BuffOpacity: state.BuffOpacity,
		BuffPanel: savedBuffPanel{BuffPanelSettings: state.BuffPanel, Mode: "dynamic"}, BSSStyle: state.BSSStyle, Accent: state.Accent, Glow: state.Glow, Blocks: state.Blocks,
		Pinned: s.pinnedImage,
	}
}

// ProfileName возвращает имя сохранённого профиля только при совпадении настроек.
func (s *Session) ProfileName() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.matchesProfile(s.activeProfile) {
		return s.activeProfile
	}
	return currentConfigName
}

func (s *Session) matchesProfile(name string) bool {
	if s.configDir == "" || !validProfileName(name) {
		return false
	}
	path := filepath.Join(s.profilesDir(), name)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > 64<<10 {
		return false
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	config, err := decodeConfig(data)
	if err != nil {
		return false
	}
	config.ActiveProfile = ""
	config.Images = nil
	config.NextID = 0
	return reflect.DeepEqual(s.snapshotConfig(), config)
}

func (s *Session) profilesDir() string {
	return filepath.Join(s.configDir, "Profiles")
}

func (s *Session) currentPath() string {
	return filepath.Join(s.configDir, currentConfigName)
}

// migrateLegacyConfigs переносит только читаемые конфиги версии 1.
// При совпадении имён сохранённые профили получают отдельное имя.
func (s *Session) migrateLegacyConfigs() error {
	current := filepath.Join(s.configDir, "Current.json")
	if _, err := os.Lstat(s.currentPath()); errors.Is(err, os.ErrNotExist) {
		if info, err := os.Lstat(current); err == nil && info.Mode().IsRegular() {
			data, err := os.ReadFile(current)
			if err != nil {
				return err
			}
			if _, err := decodeConfig(data); err != nil {
				return err
			}
			if err := os.Rename(current, s.currentPath()); err != nil {
				return err
			}
		} else if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	} else if err != nil {
		return err
	}

	folder := s.profilesDir()
	files, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	for _, file := range files {
		name := file.Name()
		ext := filepath.Ext(name)
		if !file.Type().IsRegular() || !strings.EqualFold(ext, ".json") {
			continue
		}
		base := strings.TrimSuffix(name, ext)
		if !validProfileName(base + profileExtension) {
			continue
		}
		source := filepath.Join(folder, name)
		data, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		if _, err := decodeConfig(data); err != nil {
			// В папке могут находиться другие JSON-файлы.
			continue
		}
		destination := filepath.Join(folder, base+profileExtension)
		for suffix := 1; ; suffix++ {
			_, err := os.Lstat(destination)
			if errors.Is(err, os.ErrNotExist) {
				break
			}
			if err != nil {
				return err
			}
			legacyName := fmt.Sprintf("%s (legacy %d)%s", base, suffix, profileExtension)
			if !validProfileName(legacyName) {
				legacyName = fmt.Sprintf("Legacy profile %d%s", suffix, profileExtension)
			}
			destination = filepath.Join(folder, legacyName)
		}
		if err := os.Rename(source, destination); err != nil {
			return err
		}
	}
	return nil
}

func (s *Session) imagePath(id string) string {
	return filepath.Join(s.configDir, "library", id+".bin")
}

func writeConfigFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".bssvisuals-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	if err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
