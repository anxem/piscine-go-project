package piscine

func AppendRange(min, max int) []int {
	var y []int

	for i := min; i < max; i++ {
		y = append(y, i)
	}
	return y
}
