package piscine

func Enigma(a ***int, b *int, c *******int, d ****int) {
	// Store the original values by dereferencing the pointers
	tempA := ***a
	tempB := *b
	tempC := *******c
	tempD := ****d

	// Perform the swaps according to the rules
	*******c = tempA // a into c
	****d = tempC    // c into d
	*b = tempD       // d into b
	***a = tempB     // b into a
}
