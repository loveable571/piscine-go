package main

import (
	"fmt"
	"strings"
)

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	// Create menu
	menu := map[string]food{
		"burger":  {preptime: 15},
		"chips":   {preptime: 10},
		"nuggets": {preptime: 12},
	}

	totalTime := 0

	// Split order into individual items (assuming comma-separated)
	items := strings.Split(order, ", ")

	for _, item := range items {
		item = strings.TrimSpace(strings.ToLower(item))
		if foodItem, exists := menu[item]; exists {
			totalTime += foodItem.preptime
		} else {
			// Return -1 to indicate error (item not found)
			return -1
		}
	}

	return totalTime
}

// Helper function to display results with proper error handling
func ProcessOrder(order string) {
	result := FoodDeliveryTime(order)
	if result == -1 {
		fmt.Println("404")
	} else {
		fmt.Printf("Order preparation time: %d minutes\n", result)
	}
}

func main() {
	// Test cases
	ProcessOrder("burger")         // 15 minutes
	ProcessOrder("burger, chips")  // 25 minutes
	ProcessOrder("nuggets, chips") // 22 minutes
	ProcessOrder("pizza")          // 404
}
