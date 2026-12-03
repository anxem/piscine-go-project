package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func printInt(n int) {
	zero := '0'
	if n >= 10 {
		printInt(n / 10)
	}
	digits := zero
	mod := n % 10
	for i := 0; i < mod; i++ {
		digits++
	}
	z01.PrintRune(digits)
}

func main() {
	points := &point{}
	setPoint(points)

	printStr("x = ")
	printInt(points.x)
	printStr(", y = ")
	printInt(points.y)
	printStr(("\n"))
}
