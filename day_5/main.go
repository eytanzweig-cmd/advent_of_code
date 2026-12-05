package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Button func(int) int

// Parse the input for instructions as defined in the puzzle
func populate_instructions() []Button {
	input, ferr := os.ReadFile("./d5input.txt")
	if ferr != nil {
		panic(ferr)
	}

	inst_strings := make([]string, 0)
	counter := 0
	collect_string := false

	for i := range input {
		if collect_string == false {
			if input[i] == '[' {
				collect_string = true
				inst_strings = append(inst_strings, "")
			}
			continue
		}

		if input[i] == ']' {
			collect_string = false
			counter += 1
			continue
		}

		inst_strings[counter] += string(input[i])
	}

	// Doing nothing is always an option
	func_list := []Button{func(v int) int { return v }}

	for i := range inst_strings {
		if len(inst_strings[i]) == 1 {
			A, _ := strconv.Atoi(string(inst_strings[i][0]))
			func_list = append(func_list, func(v int) int { return (v * 10) + A })
		} else if inst_strings[i] == "bksp" {
			func_list = append(func_list, func(v int) int { return v / 10 })
		} else if inst_strings[i] == "oct" {
			func_list = append(func_list, func(v int) int {
				r, _ := strconv.Atoi(strconv.FormatInt(int64(v), 8))
				return r
			})
		} else if rune(inst_strings[i][0]) == '*' {
			A, _ := strconv.Atoi(string(inst_strings[i][1]))
			func_list = append(func_list, func(v int) int { return v * A })
		} else if rune(inst_strings[i][0]) == '/' {
			A, _ := strconv.Atoi(string(inst_strings[i][1]))
			func_list = append(func_list, func(v int) int { return v / A })
		} else if strings.Contains(inst_strings[i], "->") {
			A, _ := strconv.Atoi(string(inst_strings[i][0]))
			B, _ := strconv.Atoi(string(inst_strings[i][3]))
			func_list = append(func_list, func(v int) int {
				x := strings.ReplaceAll(strconv.Itoa(v), strconv.Itoa(A), strconv.Itoa(B))
				r, _ := strconv.Atoi(x)
				return r
			})
		}
	}

	return func_list
}

func test_all_instructions(inputs []int, instructions []Button) []int {
	outputs := make([]int, 0)
	for i := range inputs {
		for inst := range instructions {
			output := instructions[inst](inputs[i])
			if output > 9999 {
				output = inputs[i]
			}
			outputs = append(outputs, output)
		}
	}
	slices.Sort(outputs)

	return slices.Compact(outputs)
}

func sum_slice(input []int) int {
	sum := 0
	for j := range input {
		sum += input[j]
	}
	return sum
}

func main() {
	instructions := populate_instructions()
	current := []int{0}    // Start from 0
	part1_repetitions := 3 // Part 1 is sum after (at most) 3 buttons
	part1_sum := 0

	for i := 0; ; i++ {
		current_len := len(current)
		current = (test_all_instructions(current, instructions))

		// sum all numbers at predefined point
		if i == part1_repetitions-1 {
			part1_sum = sum_slice(current)
		}

		if current_len == len(current) {
			break
		}
	}

	fmt.Println("Part 1:", part1_sum)
	fmt.Println("Part 2:", sum_slice(current))
}
