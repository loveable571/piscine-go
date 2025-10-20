package main

import (
	"fmt"
	"os"
)

func main() {
	// Start from index 1 to skip the program name
	for _, arg := range os.Args[1:] {
		fmt.Println(arg)
	}
}
