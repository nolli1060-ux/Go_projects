package main

import (
	"fmt"
	"strings"
)

func main() {
	const restaurantName = "Addis Eats"
	const freeDeliveryThreshold = 50000

	dishes := []string{"Doro Wat", "Shiro", "Tibs", "Injera basket"}
	prices := []int{18500, 12000, 24000, 4500}
	deliveryArea := "Bole"
	customerPhone := "0911223344"

	var subtotalSantim int
	for _, p := range prices {
		subtotalSantim += p
	}

	var ratePct float64 = 5
	serviceSantim := int(float64(subtotalSantim) * ratePct / 100)
	var feeSantim int
	switch deliveryArea {
	case "Bole":
		feeSantim = 3000
	case "Kazanchis":
		feeSantim = 3500
	case "Piassa":
		feeSantim = 4000
	case "Megenagna":
		feeSantim = 4500
	default:
		feeSantim = 5000
	}

	if subtotalSantim >= freeDeliveryThreshold {
		feeSantim = 0
	}

	grandTotalSantim := subtotalSantim + serviceSantim + feeSantim

	fmt.Println("================================")
	fmt.Printf("%s - Order Receipt\n", restaurantName)
	fmt.Println("================================")

	if strings.HasPrefix(customerPhone, "09") {
		fmt.Printf("Customer Phone: %s\n", customerPhone)
	}
	fmt.Printf("Delivery Area:  %s\n", deliveryArea)
	fmt.Println("--------------------------------")

	for i, p := range prices {
		fmt.Printf("%-15s %8.2f ETB\n", dishes[i], float64(p)/100)
	}

	fmt.Println("--------------------------------")
	fmt.Printf("Subtotal:       %8.2f ETB (%d santim)\n", float64(subtotalSantim)/100, subtotalSantim)
	fmt.Printf("Service Fee:    %8.2f ETB (%d santim)\n", float64(serviceSantim)/100, serviceSantim)
	fmt.Printf("Delivery Fee:   %8.2f ETB (%d santim)\n", float64(feeSantim)/100, feeSantim)
	fmt.Println("--------------------------------")
	fmt.Printf("Grand Total:    %8.2f ETB (%d santim)\n", float64(grandTotalSantim)/100, grandTotalSantim)
	fmt.Println("================================")
}
