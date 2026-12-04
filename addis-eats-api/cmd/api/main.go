package main

import (
	"errors"
	"fmt"

	"addis-eats-api/internal/delivery"
	"addis-eats-api/internal/menu"
	"addis-eats-api/internal/order"
)

func main() {
	const restaurantName = "Addis Eats"

	// Retrieve the full eight-dish menu from the menu package.
	dishes := menu.Menu()

	// ------------------------------------------------------------
	// Test 1: Valid Order
	// ------------------------------------------------------------
	fmt.Println("=== Test 1: Valid Order ===")

	validOrder := order.Order{Area: "Bole"}

	// Use & to take a pointer to validOrder so we can see how AddItem
	// updates the original struct through its pointer receiver.
	orderPtr := &validOrder
	orderPtr.AddItem(dishes[0]) // Doro Wat (18500 santim)
	orderPtr.AddItem(dishes[1]) // Shiro (12000 santim)
	orderPtr.AddItem(dishes[2]) // Tibs (24000 santim)
	orderPtr.AddItem(dishes[3]) // Injera basket (4500 santim)

	subtotalSantim := validOrder.SubtotalSantim()
	grandTotalSantim, err := validOrder.TotalSantim()
	if err != nil {
		fmt.Printf("Unexpected error: %v\n", err)
		return
	}

	fmt.Println("================================")
	fmt.Printf("%s - Order Receipt\n", restaurantName)
	fmt.Println("================================")
	fmt.Printf("Delivery Area: %s\n", validOrder.Area)
	fmt.Printf("Items in Order: %d (slice capacity: %d)\n", len(validOrder.Items), cap(validOrder.Items))
	fmt.Println("--------------------------------")
	for _, item := range validOrder.Items {
		fmt.Printf("%-15s %8.2f ETB\n", item.Name, float64(item.PriceSantim)/100)
	}
	fmt.Println("--------------------------------")
	fmt.Printf("Subtotal:       %8.2f ETB (%d santim)\n", float64(subtotalSantim)/100, subtotalSantim)
	fmt.Printf("Grand Total:    %8.2f ETB (%d santim)\n", float64(grandTotalSantim)/100, grandTotalSantim)
	fmt.Println("================================")
	fmt.Println()

	// ------------------------------------------------------------
	// Test 2: Empty Order
	// ------------------------------------------------------------
	fmt.Println("=== Test 2: Empty Order ===")

	emptyOrder := order.Order{Area: "Bole"}
	_, err = emptyOrder.TotalSantim()
	if err != nil {
		if errors.Is(err, order.ErrEmptyOrder) {
			fmt.Println("Cannot calculate total: your order is empty. Please add at least one dish.")
		} else {
			fmt.Printf("Unexpected error: %v\n", err)
		}
	}
	fmt.Println()

	// ------------------------------------------------------------
	// Test 3: Unserved Delivery Area
	// ------------------------------------------------------------
	fmt.Println("=== Test 3: Unserved Delivery Area ===")

	unservedOrder := order.Order{Area: "Ayat"}
	unservedOrder.AddItem(dishes[0])

	_, err = unservedOrder.TotalSantim()
	if err != nil {
		if errors.Is(err, delivery.ErrUnservedArea) {
			fmt.Printf("Sorry, we do not currently deliver to %q (error: %v).\n", unservedOrder.Area, err)
		} else {
			fmt.Printf("Unexpected error: %v\n", err)
		}
	}
}
