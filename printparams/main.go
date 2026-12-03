package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	arguments := os.Args[1:]
	for _, r := range arguments {
		for _, w := range r {
			z01.PrintRune(w)
		}
		z01.PrintRune('\n')
	}
}
