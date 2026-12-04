package menu

// memoryStore holds the Addis Eats menu in memory using a slice.
type memoryStore struct {
	dishes []Dish
}

// NewMemoryStore creates an in-memory store preloaded with the eight Addis Eats dishes.
func NewMemoryStore() *memoryStore {
	return &memoryStore{
		dishes: []Dish{
			{ID: "d1", Name: "Doro Wat", PriceSantim: 18500, IsFasting: false, Note: "House specialty"},
			{ID: "d2", Name: "Shiro", PriceSantim: 12000, IsFasting: true, Note: "Vegan chickpea stew"},
			{ID: "d3", Name: "Tibs", PriceSantim: 24000, IsFasting: false},
			{ID: "d4", Name: "Injera basket", PriceSantim: 4500, IsFasting: true},
			{ID: "d5", Name: "Beyaynetu", PriceSantim: 16000, IsFasting: true, Note: "Mixed fasting platter"},
			{ID: "d6", Name: "Kitfo", PriceSantim: 26000, IsFasting: false},
			{ID: "d7", Name: "Misir Wat", PriceSantim: 13500, IsFasting: true},
			{ID: "d8", Name: "Key Wat", PriceSantim: 22000, IsFasting: false},
		},
	}
}

// All returns all dishes in the menu.
func (s *memoryStore) All() ([]Dish, error) {
	return s.dishes, nil
}

// ByID finds and returns the dish matching id, or ErrNotFound if it does not exist.
func (s *memoryStore) ByID(id string) (Dish, error) {
	for _, d := range s.dishes {
		if d.ID == id {
			return d, nil
		}
	}
	return Dish{}, ErrNotFound
}
