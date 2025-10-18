package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	programPath := os.Args[0]
	pathParts := strings.Split(programPath, "/")
	programName := pathParts[len(pathParts)-1]
	fmt.Println(programName)
}
