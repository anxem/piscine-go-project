package main

import (
	"bufio"
	"io"
	"os"

	"github.com/01-edu/z01"
)

func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
}

func FileToPrint(fileName string) {
	file, err := os.Open(fileName)
	if err != nil {
		printStr("ERROR: " + err.Error() + "\n")
		os.Exit(1)
	}
	defer file.Close()

	reader := bufio.NewReader(file)

	for {
		ch, err := reader.ReadByte()
		if err == io.EOF {
			break
		}
		z01.PrintRune(rune(ch))
	}
}

func main() {
	arg := os.Args[1:]

	if len(arg) == 0 {
		reader := bufio.NewReader(os.Stdin)
		for {
			ch, err := reader.ReadByte()
			if err == io.EOF {
				break
			}
			z01.PrintRune(rune(ch))
		}
		return
	}
	for _, fileName := range arg {
		FileToPrint(fileName)
	}
}
