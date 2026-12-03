package piscine

func Any(f func(string) bool, a []string) bool {
	if f == nil {
		return false
	}
	for _, t := range a {
		if f(t) {
			return true
		}
	}
	return false
}
