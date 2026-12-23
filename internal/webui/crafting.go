package webui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"bssvisuals/internal/crafting"
)

type InventoryScanner func(context.Context) (map[string]int64, error)

func (s *Session) SetInventoryScanner(scanner InventoryScanner) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inventoryScanner = scanner
}

// InventorySavedAt возвращает время сохранения библиотеки для Overview.
func (s *Session) InventorySavedAt() time.Time {
	if s.configDir != "" {
		if info, err := os.Stat(filepath.Join(s.configDir, "CraftingInventory.json")); err == nil && info.Mode().IsRegular() {
			return info.ModTime()
		}
	}
	return time.Time{}
}

func (s *Session) registerCrafting(mux *http.ServeMux, openFolder func(string) bool) {
	mux.HandleFunc("POST /api/crafting/scan", s.scanCraftingInventory)
	mux.HandleFunc("POST /api/crafting/open-scan-logs", func(w http.ResponseWriter, r *http.Request) {
		if s.configDir == "" || openFolder == nil {
			http.Error(w, "The scan logs folder is unavailable.", http.StatusServiceUnavailable)
			return
		}
		folder := filepath.Join(s.configDir, "CraftingScanLogs")
		if err := os.MkdirAll(folder, 0700); err != nil || !openFolder(folder) {
			http.Error(w, "Could not open the scan logs folder.", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.HandleFunc("GET /api/crafting/inventory", s.getCraftingInventory)
	mux.HandleFunc("POST /api/crafting/inventory", s.saveCraftingInventory)
	mux.HandleFunc("GET /api/crafting/catalog", func(w http.ResponseWriter, r *http.Request) {
		recipes, err := crafting.Recipes()
		if err != nil {
			writeCraftingError(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(recipes)
	})
	mux.HandleFunc("GET /api/crafting/example-inventory", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(crafting.ExampleInventory())
	})
	mux.HandleFunc("GET /api/crafting/icons/{item}", func(w http.ResponseWriter, r *http.Request) {
		data, ok := crafting.Icon(r.PathValue("item"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "image/webp")
		w.Write(data)
	})
	mux.HandleFunc("POST /api/crafting/calculate", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			RecipeID  string           `json:"recipeId"`
			Quantity  int64            `json:"quantity"`
			Inventory map[string]int64 `json:"inventory"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF || request.Inventory == nil || len(request.Inventory) > 256 {
			http.Error(w, "Invalid crafting calculation.", http.StatusBadRequest)
			return
		}
		result, err := crafting.Calculate(request.RecipeID, request.Quantity, request.Inventory)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
	})
}

func (s *Session) scanCraftingInventory(w http.ResponseWriter, r *http.Request) {
	var request struct{}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF {
		http.Error(w, "Invalid inventory scan request.", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	scan := s.inventoryScanner
	s.mu.Unlock()
	if scan == nil {
		http.Error(w, "The Roblox inventory scanner is unavailable.", http.StatusServiceUnavailable)
		return
	}
	if !s.inventoryScanMu.TryLock() {
		http.Error(w, "An inventory scan is already running.", http.StatusConflict)
		return
	}
	defer s.inventoryScanMu.Unlock()

	// У обычных запросов WebUI короткий таймаут. Прокрутка списка занимает дольше.
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(80 * time.Second)); err != nil {
		http.Error(w, "The inventory scan could not start.", http.StatusInternalServerError)
		return
	}
	inventory, err := scan(r.Context())
	if err != nil {
		fmt.Printf("  [crafting] inventory scan: %v\n", err)
		if len(inventory) == 0 {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		w.Header().Set("X-Inventory-Partial", "true")
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(inventory)
}

func (s *Session) getCraftingInventory(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if s.configDir == "" {
		json.NewEncoder(w).Encode(nil)
		return
	}
	data, err := os.ReadFile(filepath.Join(s.configDir, "CraftingInventory.json"))
	if os.IsNotExist(err) {
		json.NewEncoder(w).Encode(nil)
		return
	}
	var inventory map[string]int64
	if err != nil || json.Unmarshal(data, &inventory) != nil || !validCraftingInventory(inventory) {
		http.Error(w, "Could not read the saved inventory.", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(inventory)
}

func (s *Session) saveCraftingInventory(w http.ResponseWriter, r *http.Request) {
	var inventory map[string]int64
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 64<<10))
	if decoder.Decode(&inventory) != nil || decoder.Decode(new(any)) != io.EOF || !validCraftingInventory(inventory) {
		http.Error(w, "Invalid inventory counts.", http.StatusBadRequest)
		return
	}
	if s.configDir == "" {
		http.Error(w, "The inventory folder is unavailable.", http.StatusServiceUnavailable)
		return
	}
	data, err := json.MarshalIndent(inventory, "", "  ")
	if err == nil {
		err = writeConfigFile(filepath.Join(s.configDir, "CraftingInventory.json"), data)
	}
	if err != nil {
		fmt.Printf("  [crafting] inventory save: %v\n", err)
		http.Error(w, "Could not save inventory counts.", http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func validCraftingInventory(inventory map[string]int64) bool {
	if inventory == nil || len(inventory) > 256 {
		return false
	}
	recipes, err := crafting.Recipes()
	if err != nil {
		return false
	}
	materials := make(map[string]bool)
	for _, recipe := range recipes {
		for _, ingredient := range recipe.Ingredients {
			materials[ingredient.Item] = true
		}
	}
	for item, count := range inventory {
		if !materials[item] || count < 0 || count > 9_007_199_254_740_991 {
			return false
		}
	}
	return true
}

func writeCraftingError(w http.ResponseWriter, err error) {
	fmt.Printf("  [crafting] recipe data unavailable: %v\n", err)
	http.Error(w, "Crafting recipes are unavailable.", http.StatusInternalServerError)
}
