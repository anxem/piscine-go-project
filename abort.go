package piscine

func Abort(a, b, c, d, e int) int {
	v := []int{a, b, c, d, e}
	sortInt(v)
	abc := (len(v) + 1) / 2
	return v[abc-1]
}

func sortInt(n []int) {
	for i := 0; i < len(n); i++ {
		for j := i + 1; j < len(n); j++ {
			if n[i] > n[j] {
				n[j], n[i] = n[i], n[j]
			}
		}
	}
}
