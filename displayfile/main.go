package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	input := os.Args[1:]

	if len(input) == 0 {
		fmt.Println("File name missing")
		return
	}

	if len(input) > 1 {
		fmt.Println("Too many arguments")
		return
	}

	fileName := input[0]

	file, _ := os.Open(fileName)

	defer file.Close()

	io.Copy(os.Stdout, file)
}
