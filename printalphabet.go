package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("usage: go run . \text\"")
		return
	}
	input := os.Args[1]
	data, err := os.ReadFile("standard.txt")
	if err != nil {
		fmt.Println("error reading file", err)
		return
	}

	if len(os.Args) == 3 {
		data, err = os.ReadFile(os.Args[2] + ".txt")
		if err != nil {
			fmt.Println(err)
		}

		Accimap := make(map[rune][]string)
		line := strings.Split(string(data), "\n")
		char := rune(32)
		for i := 0; i < len(line); i += 9 {
			if i+8 >= len(line) {
				break
			}
			Accimap[char] = line[i : i+8]
			char++
		}
		for row := 0; row < 8; row++ {
			for _, ch := range input {
				if art, ok := Accimap[ch]; ok {
					fmt.Print(art[row])
				}
			}
			fmt.Println()
		}

	}
}
