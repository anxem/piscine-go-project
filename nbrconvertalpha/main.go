package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]
	upper := false

	// Check for --upper flag
	if len(args) > 0 && args[0] == "--upper" {
		upper = true
		args = args[1:]
	}

	// If no number arguments, print nothing (no newline) and exit
	if len(args) == 0 {
		return
	}

	for _, arg := range args {
		n := atoi(arg)

		// invalid or out of range => print space
		if n < 1 || n > 26 {
			z01.PrintRune(' ')
			continue
		}

		letter := rune('a' + n - 1)
		if upper {
			letter = rune('A' + n - 1)
		}
		z01.PrintRune(letter)
	}

	z01.PrintRune('\n')
}

// Custom atoi function (no strconv)
func atoi(s string) int {
	n := 0
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0
		}
		n = n*10 + int(r-'0')
	}
	return n
}
