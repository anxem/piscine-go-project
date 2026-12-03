package piscine

func Rot14(s string) string {
	x := []rune{}
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			r = 'a' + (r-'a'+14)%26
		} else if r >= 'A' && r <= 'Z' {
			r = 'A' + (r-'A'+14)%26
		}
		x = append(x, r)
	}
	return string(x)
}
