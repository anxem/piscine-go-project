package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	x := os.Args[0]

	// Find the last '/' in the path (to remove "./" or full path)
	lastSlash := -1
	for i, r := range x {
		if r == '/' {
			lastSlash = i
		}
	}

	// Print only the part after the last '/'
	for i, r := range x {
		if i > lastSlash {
			z01.PrintRune(r)
		}
	}
	z01.PrintRune('\n')
}
