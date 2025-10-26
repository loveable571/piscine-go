package piscine

type food struct {
	preptime int
}

func FoodDeliveryTime(order string) int {
	// Create a map of food items with their preparation times
	menu := map[string]food{
		"burger":  {preptime: 15},
		"chips":   {preptime: 10},
		"nuggets": {preptime: 12},
	}

	// Check if the order exists in the menu
	if item, exists := menu[order]; exists {
		return item.preptime
	}

	// Return 404 if item doesn't exist
	return 404
}
