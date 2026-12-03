package piscine

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	kk := max - min
	y := make([]int, kk)
	for i := 0; i < kk; i++ {
		y[i] = min + i
	}
	return y
}
