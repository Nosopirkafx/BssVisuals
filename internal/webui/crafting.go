package webui

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"bssvisuals/internal/crafting"
)

type InventoryScanner func(context.Context) (map[string]int64, error)

func (s *Session) SetInventoryScanner(scanner InventoryScanner) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.inventoryScanner = scanner
}

func (s *Session) registerCrafting(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/crafting/scan", s.scanCraftingInventory)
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
	var request struct {
		RecipeID string `json:"recipeId"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 512))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&request) != nil || decoder.Decode(new(any)) != io.EOF || request.RecipeID != "coconut_canister" {
		http.Error(w, "Inventory scanning is available for Coconut Canister.", http.StatusBadRequest)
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
	if err := http.NewResponseController(w).SetWriteDeadline(time.Now().Add(60 * time.Second)); err != nil {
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

func writeCraftingError(w http.ResponseWriter, err error) {
	fmt.Printf("  [crafting] recipe data unavailable: %v\n", err)
	http.Error(w, "Crafting recipes are unavailable.", http.StatusInternalServerError)
}
