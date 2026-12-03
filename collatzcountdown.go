package piscine

func CollatzCountdown(s int) int {
	if s <= 0 {
		return -1
	}

	num := 0
	for s != 1 {
		if s%2 == 0 {
			s = s / 2
		} else {
			s = s*3 + 1
		}
		num++
	}
	return num
}
