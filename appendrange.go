package main

import (
	"fmt"
	"piscine" // if piscine is in your GOPATH
)

func main() {
	fmt.Println(piscine.AppendRange(5, 10)) // [5 6 7 8 9]
	fmt.Println(piscine.AppendRange(10, 5)) // []
	fmt.Println(piscine.AppendRange(5, 5))  // []
}
