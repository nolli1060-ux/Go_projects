package menu

type memoryStore struct {
	dishes []Dish
}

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

func (s *memoryStore) All() ([]Dish, error) {
	if len(s.dishes) == 0 {
		return []Dish{}, nil
	}
	return s.dishes, nil
}

func (s *memoryStore) ByID(id string) (Dish, error) {
	for _, d := range s.dishes {
		if d.ID == id {
			return d, nil
		}
	}
	return Dish{}, ErrNotFound
}
