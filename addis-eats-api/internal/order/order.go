package order

import (
	"errors"
	"fmt"

	"addis-eats-api/internal/delivery"
	"addis-eats-api/internal/menu"
)

const freeDeliveryThresholdSantim = 50000

var ErrEmptyOrder = errors.New("empty order")

type Order struct {
	Items []menu.Dish
	Area  string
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

func (o Order) TotalSantim() (int, error) {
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

	return subtotalSantim + serviceFee + deliveryFee, nil
}
