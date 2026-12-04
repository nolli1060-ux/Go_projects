package menu

import "errors"

// ErrNotFound is returned when a requested dish ID does not exist in the menu.
var ErrNotFound = errors.New("dish not found")

// Dish represents a single food item on the Addis Eats menu.
type Dish struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	PriceSantim int    `json:"price_santim"`
	IsFasting   bool   `json:"is_fasting"`
	Note        string `json:"note,omitempty"`
}

// DishReader defines the operations needed to read dishes from a store.
type DishReader interface {
	All() ([]Dish, error)
	ByID(id string) (Dish, error)
}
