package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		panic(err)
	}

	var chunk string
	var input_length int = len(input)
	for idx := 0; idx <= input_length; idx += 16 {
		chunk = string(input[idx : idx+16])
		fmt.Printf("%08x : % 02x |%s|", idx, chunk, chunk)
		fmt.Println()
	}
}
