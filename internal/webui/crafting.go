package webui

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"bssvisuals/internal/crafting"
)

func (s *Session) registerCrafting(mux *http.ServeMux) {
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

func writeCraftingError(w http.ResponseWriter, err error) {
	fmt.Printf("  [crafting] recipe data unavailable: %v\n", err)
	http.Error(w, "Crafting recipes are unavailable.", http.StatusInternalServerError)
}
