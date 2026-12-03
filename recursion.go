package piscine

func Recursion(x int) int {
	if x == 1 {
		return 1
	}
	if x > 1 {
		return x + Recursion(x-1)
	}
	return 1
}
