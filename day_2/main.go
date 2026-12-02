package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	input, ferr := os.ReadFile("./d2input.txt")
	if ferr != nil {
		panic(ferr)
	}

	instructions := []int{1}
	roygbv := "roygbv"

	for i := range input {
		r := rune(input[i])
		if strings.ContainsRune(roygbv, r) {
			instructions = append(instructions, strings.IndexRune(roygbv, r)+1)
		}
	}

	total_steps := 0

	for i := 1; i < len(instructions); i++ {
		steps := instructions[i] - instructions[i-1]
		if steps > 0 {
			total_steps += steps
		} else {
			total_steps += 6 + steps
		}
	}

	fmt.Println("Part1:", total_steps)

	fmt.Println("Part2:", (len(instructions)*6)-11)
}
