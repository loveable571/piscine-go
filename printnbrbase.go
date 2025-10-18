package main

import (
	"os"
	"strings"
)

func main() {
	programPath := os.Args[0]
	pathParts := strings.Split(programPath, "/")
	programName := pathParts[len(pathParts)-1]
	print(programName)
}
