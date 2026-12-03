package piscine

func ConcatParams(args []string) string {
	tLen := len(args)
	// text := make([]string, tLen)

	word := ""
	for i := 0; i < tLen; i++ {
		word += args[i]
		if i < tLen-1 {
			word += "\n"
		}
	}
	return word
}
