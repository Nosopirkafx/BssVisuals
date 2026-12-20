package crafting

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"sync"
)

//go:embed recipes.json icons/*.webp
var assets embed.FS

type Ingredient struct {
	Item     string `json:"item"`
	Quantity int64  `json:"quantity"`
}

type Recipe struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Category    string       `json:"category"`
	Honey       int64        `json:"honey,omitempty"`
	Unlock      string       `json:"unlock,omitempty"`
	Ingredients []Ingredient `json:"ingredients"`
}

type ItemRow struct {
	Item     string    `json:"item"`
	Name     string    `json:"name"`
	Have     int64     `json:"have"`
	Required int64     `json:"required"`
	Missing  int64     `json:"missing"`
	Children []ItemRow `json:"children,omitempty"`
}

type InventoryRow struct {
	Item  string `json:"item"`
	Name  string `json:"name"`
	Count int64  `json:"count"`
}

type Calculation struct {
	RecipeID      string         `json:"recipeId"`
	RecipeName    string         `json:"recipeName"`
	Category      string         `json:"category"`
	Quantity      int64          `json:"quantity"`
	HoneyCost     int64          `json:"honeyCost"`
	Unlock        string         `json:"unlock,omitempty"`
	Ingredients   []ItemRow      `json:"ingredients"`
	BaseMaterials []ItemRow      `json:"baseMaterials"`
	ScannedItems  []InventoryRow `json:"scannedItems"`
}

var (
	catalogOnce sync.Once
	catalog     []Recipe
	byID        map[string]Recipe
	catalogErr  error
)

func Recipes() ([]Recipe, error) {
	loadCatalog()
	if catalogErr != nil {
		return nil, catalogErr
	}
	result := make([]Recipe, len(catalog))
	copy(result, catalog)
	for i := range result {
		result[i].Ingredients = append([]Ingredient(nil), result[i].Ingredients...)
	}
	return result, nil
}

func RecipeByID(id string) (Recipe, bool, error) {
	loadCatalog()
	if catalogErr != nil {
		return Recipe{}, false, catalogErr
	}
	recipe, ok := byID[id]
	recipe.Ingredients = append([]Ingredient(nil), recipe.Ingredients...)
	return recipe, ok, nil
}

func Icon(id string) ([]byte, bool) {
	if !validID(id) {
		return nil, false
	}
	data, err := assets.ReadFile("icons/" + id + ".webp")
	return data, err == nil
}

func ExampleInventory() map[string]int64 {
	return map[string]int64{
		"coconut":         357,
		"tropical_drink":  167,
		"red_extract":     103,
		"blue_extract":    181,
		"refreshing_vial": 1,
		"strawberry":      838,
		"royal_jelly":     21,
	}
}

func Calculate(recipeID string, quantity int64, inventory map[string]int64) (Calculation, error) {
	loadCatalog()
	if catalogErr != nil {
		return Calculation{}, catalogErr
	}
	recipe, ok := byID[recipeID]
	if !ok {
		return Calculation{}, errors.New("unknown crafting item")
	}
	if quantity < 1 || quantity > 9999 {
		return Calculation{}, errors.New("choose an amount between 1 and 9999")
	}
	for item, count := range inventory {
		if !validID(item) || count < 0 {
			return Calculation{}, errors.New("invalid inventory amount")
		}
	}
	honey, ok := multiply(recipe.Honey, quantity)
	if !ok {
		return Calculation{}, errors.New("crafting amount is too large")
	}

	remaining := make(map[string]int64, len(inventory))
	original := make(map[string]int64, len(inventory))
	for item, count := range inventory {
		remaining[item], original[item] = count, count
	}
	baseDemand := make(map[string]int64)
	baseOrder := make([]string, 0)
	seenBase := make(map[string]bool)
	result := Calculation{
		RecipeID: recipe.ID, RecipeName: recipe.Name, Category: recipe.Category,
		Quantity: quantity, HoneyCost: honey, Unlock: recipe.Unlock,
		Ingredients:   make([]ItemRow, 0, len(recipe.Ingredients)),
		BaseMaterials: make([]ItemRow, 0),
	}

	var expand func(string, int64, map[string]bool) (ItemRow, error)
	expand = func(item string, required int64, parents map[string]bool) (ItemRow, error) {
		if required < 1 {
			return ItemRow{}, errors.New("invalid ingredient amount")
		}
		have := remaining[item]
		used := min(have, required)
		remaining[item] = have - used
		missing := required - used
		row := ItemRow{Item: item, Name: itemName(item), Have: have, Required: required, Missing: missing}

		childRecipe, craftable := byID[item]
		if !craftable {
			if !seenBase[item] {
				seenBase[item] = true
				baseOrder = append(baseOrder, item)
			}
			total, ok := add(baseDemand[item], required)
			if !ok {
				return ItemRow{}, errors.New("crafting amount is too large")
			}
			baseDemand[item] = total
			return row, nil
		}
		if missing == 0 {
			return row, nil
		}
		if parents[item] {
			return ItemRow{}, fmt.Errorf("recipe cycle at %s", item)
		}
		nextParents := make(map[string]bool, len(parents)+1)
		for parent := range parents {
			nextParents[parent] = true
		}
		nextParents[item] = true
		row.Children = make([]ItemRow, 0, len(childRecipe.Ingredients))
		for _, ingredient := range childRecipe.Ingredients {
			needed, ok := multiply(ingredient.Quantity, missing)
			if !ok {
				return ItemRow{}, errors.New("crafting amount is too large")
			}
			child, err := expand(ingredient.Item, needed, nextParents)
			if err != nil {
				return ItemRow{}, err
			}
			row.Children = append(row.Children, child)
		}
		return row, nil
	}

	for _, ingredient := range recipe.Ingredients {
		needed, ok := multiply(ingredient.Quantity, quantity)
		if !ok {
			return Calculation{}, errors.New("crafting amount is too large")
		}
		row, err := expand(ingredient.Item, needed, map[string]bool{})
		if err != nil {
			return Calculation{}, err
		}
		result.Ingredients = append(result.Ingredients, row)
	}
	for _, item := range baseOrder {
		required := baseDemand[item]
		have := original[item]
		result.BaseMaterials = append(result.BaseMaterials, ItemRow{
			Item: item, Name: itemName(item), Have: have, Required: required,
			Missing: max(int64(0), required-have),
		})
	}
	result.ScannedItems = inventoryRows(inventory)
	return result, nil
}

func loadCatalog() {
	catalogOnce.Do(func() {
		data, err := assets.ReadFile("recipes.json")
		if err != nil {
			catalogErr = err
			return
		}
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&catalog); err != nil {
			catalogErr = err
			return
		}
		if err := decoder.Decode(new(any)); !errors.Is(err, io.EOF) {
			catalogErr = errors.New("unexpected data after crafting recipes")
			return
		}
		byID = make(map[string]Recipe, len(catalog))
		for _, recipe := range catalog {
			if !validID(recipe.ID) || strings.TrimSpace(recipe.Name) == "" || strings.TrimSpace(recipe.Category) == "" || recipe.Honey < 0 || len(recipe.Ingredients) == 0 {
				catalogErr = fmt.Errorf("invalid recipe %q", recipe.ID)
				return
			}
			if _, exists := byID[recipe.ID]; exists {
				catalogErr = fmt.Errorf("duplicate recipe %q", recipe.ID)
				return
			}
			for _, ingredient := range recipe.Ingredients {
				if !validID(ingredient.Item) || ingredient.Quantity < 1 {
					catalogErr = fmt.Errorf("invalid ingredient in recipe %q", recipe.ID)
					return
				}
				if _, ok := Icon(ingredient.Item); !ok {
					catalogErr = fmt.Errorf("missing icon for ingredient %q", ingredient.Item)
					return
				}
			}
			byID[recipe.ID] = recipe
		}
	})
}

func inventoryRows(inventory map[string]int64) []InventoryRow {
	rows := make([]InventoryRow, 0, len(inventory))
	for item, count := range inventory {
		rows = append(rows, InventoryRow{Item: item, Name: itemName(item), Count: count})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Name < rows[j].Name })
	return rows
}

func itemName(id string) string {
	if recipe, ok := byID[id]; ok {
		return recipe.Name
	}
	parts := strings.Split(id, "_")
	for i, part := range parts {
		if part != "" {
			parts[i] = strings.ToUpper(part[:1]) + part[1:]
		}
	}
	return strings.Join(parts, " ")
}

func validID(id string) bool {
	if id == "" {
		return false
	}
	for _, char := range id {
		if char < 'a' || char > 'z' {
			if char < '0' || char > '9' {
				if char != '_' {
					return false
				}
			}
		}
	}
	return true
}

func multiply(left, right int64) (int64, bool) {
	if left < 0 || right < 0 || (left != 0 && right > math.MaxInt64/left) {
		return 0, false
	}
	return left * right, true
}

func add(left, right int64) (int64, bool) {
	if right > 0 && left > math.MaxInt64-right {
		return 0, false
	}
	return left + right, true
}
