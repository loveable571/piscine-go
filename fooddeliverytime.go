package piscine

type Food struct {
	Preptime int
}

func FoodDeliveryTime(order string) int {
	// Create menu
	menu := map[string]Food{
		"burger":  {Preptime: 15},
		"chips":   {Preptime: 10},
		"nuggets": {Preptime: 12},
	}

	// Check if the ordered item exists in the menu
	if item, exists := menu[order]; exists {
		return item.Preptime
	}

	// Return -1 to indicate error (since function must return int)
	return -1
}
