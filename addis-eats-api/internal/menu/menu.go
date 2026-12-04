package menu

// Dish represents a single food item on the Addis Eats menu.
type Dish struct {
	Name        string
	PriceSantim int
	IsFasting   bool
}
func Menu() []Dish {
	return []Dish{
		{Name: "Doro Wat", PriceSantim: 18500, IsFasting: false},
		{Name: "Shiro", PriceSantim: 12000, IsFasting: true},
		{Name: "Tibs", PriceSantim: 24000, IsFasting: false},
		{Name: "Injera basket", PriceSantim: 4500, IsFasting: true},
		{Name: "Beyaynetu", PriceSantim: 16000, IsFasting: true},
		{Name: "Kitfo", PriceSantim: 26000, IsFasting: false},
		{Name: "Misir Wat", PriceSantim: 13500, IsFasting: true},
		{Name: "Key Wat", PriceSantim: 22000, IsFasting: false},
	}
}
