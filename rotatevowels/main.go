package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	args := os.Args[1:]

	// If no arguments, print newline and exit
	if len(args) == 0 {
		z01.PrintRune('\n')
		return
	}

	// Join args with a single space between them (preserve spaces)
	var text string
	for i, a := range args {
		if i > 0 {
			text += " "
		}
		text += a
	}

	runes := []rune(text)

	// Collect vowel indices (y is NOT a vowel)
	vowelIdx := []int{}
	for i, r := range runes {
		if isVowel(r) {
			vowelIdx = append(vowelIdx, i)
		}
	}

	// If no vowels, print original text
	if len(vowelIdx) == 0 {
		for _, r := range runes {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
		return
	}

	// Mirror vowels: swap first with last, second with second-last, ...
	for i := 0; i < len(vowelIdx)/2; i++ {
		a := vowelIdx[i]
		b := vowelIdx[len(vowelIdx)-1-i]
		runes[a], runes[b] = runes[b], runes[a]
	}

	// Print result
	for _, r := range runes {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

func isVowel(r rune) bool {
	return r == 'a' || r == 'A' ||
		r == 'e' || r == 'E' ||
		r == 'i' || r == 'I' ||
		r == 'o' || r == 'O' ||
		r == 'u' || r == 'U'
}
