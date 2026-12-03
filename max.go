package piscine

func Max(a []int) int {
	bigValue := 0
	for i := 0; i < len(a); i++ {
		if a[i] > bigValue {
			bigValue = a[i]
		}
	}
	return bigValue
}
