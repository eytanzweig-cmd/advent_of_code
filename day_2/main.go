package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	input, ferr := os.ReadFile("./d2input.txt")
	if ferr != nil {
		panic(ferr)
	}

	instructions := []int{0}
	roygbv := "roygbv"

	transition_set := make([]int, 0)

	for i := range input {
		r := rune(input[i])
		if strings.ContainsRune(roygbv, r) {
			x := strings.IndexRune(roygbv, r)
			instructions = append(instructions, x)
			if !slices.Contains(transition_set, x) {
				transition_set = append(transition_set, x)
			}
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

	// The highest amount of steps between to instructions is 6 if they are identical
	// The next highest amount of steps is 5 if you go from a position to the immediately preceding position
	// So the highest solution is to bunch all of each colour together, then sort them in opposite order starting from R:
	// R>V>B>G>Y>O.
	//
	// So the maximum movement is (6*the amount of instructions -1) - the total amount of transitions

	transition_loss := 0

	// Calculate the amount lost from transitions
	//
	for i := range transition_set {
		max_transition := 0
		if transition_set[i] == slices.Max(transition_set) { // We don't need to transition back to the starting position
			continue
		}
		for j := range transition_set {
			if i == j {
				continue
			}
			trans := transition_set[i] - transition_set[j]
			if trans < 0 {
				trans += 6
			}
			if trans > max_transition {
				max_transition = trans
			}
		}
		fmt.Println(i, max_transition)
		transition_loss += (6 - max_transition)
	}
	fmt.Println("Part2:", ((len(instructions)-1)*6)-transition_loss)
}
