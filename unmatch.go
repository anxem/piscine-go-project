package piscine

func Unmatch(a []int) int {
	for _, r := range a {
		x := 0
		for _, m := range a {
			if r == m {
				x++
			}
		}
		if x%2 != 0 {
			return r
		}
	}
	return -1
}
