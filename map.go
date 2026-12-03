package piscine

func Map(f func(int) bool, a []int) []bool {
	x := make([]bool, len(a))
	for i, t := range a {
		x[i] = f(t)
	}
	return x
}
