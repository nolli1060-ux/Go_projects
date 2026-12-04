package order

import (
	"errors"
	"fmt"
	"time"

	"addis-eats-api/internal/delivery"
	"addis-eats-api/internal/menu"
)

const freeDeliveryThresholdSantim = 50000

var (
	ErrEmptyOrder = errors.New("empty order")

	ErrNotFound = errors.New("order not found")
)

type Order struct {
	ID          string      `json:"id"`
	Area        string      `json:"area"`
	Phone       string      `json:"phone"`
	Items       []menu.Dish `json:"items"`
	Subtotal    int         `json:"subtotal_santim"`
	ServiceFee  int         `json:"service_fee_santim"`
	DeliveryFee int         `json:"delivery_fee_santim"`
	Total       int         `json:"total_santim"`
	PlacedAt    time.Time   `json:"placed_at"`
}

type Store interface {
	Save(o Order) (Order, error)
	ByID(id string) (Order, error)
}

func New(area, phone string, items []menu.Dish) Order {
	return Order{
		Area:  area,
		Phone: phone,
		Items: items,
	}
}

func (o *Order) AddItem(d menu.Dish) {
	o.Items = append(o.Items, d)
}

func (o Order) SubtotalSantim() int {
	subtotal := 0
	for _, item := range o.Items {
		subtotal += item.PriceSantim
	}
	return subtotal
}

func (o *Order) TotalSantim() (int, error) {
	if len(o.Items) == 0 {
		return 0, ErrEmptyOrder
	}

	subtotalSantim := o.SubtotalSantim()
	serviceFee := int(float64(subtotalSantim) * 0.05)

	deliveryFee, err := delivery.FeeSantim(o.Area)
	if err != nil {
		return 0, fmt.Errorf("delivery fee for %q: %w", o.Area, err)
	}

	if subtotalSantim >= freeDeliveryThresholdSantim {
		deliveryFee = 0
	}

	total := subtotalSantim + serviceFee + deliveryFee

	o.Subtotal = subtotalSantim
	o.ServiceFee = serviceFee
	o.DeliveryFee = deliveryFee
	o.Total = total

	return total, nil
}
