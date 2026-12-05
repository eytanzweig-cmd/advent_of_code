package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Instruction struct {
	Type string
	A    int
	B    int
}

// Hardcode for now, improve later
func populate_instructions() []Instruction {
	inst_list := []Instruction{
		Instruction{Type: "AppendRight", A: 2},
		Instruction{Type: "AppendRight", A: 9},
		Instruction{Type: "Mult", A: 6},
		Instruction{Type: "Mult", A: 9},
		Instruction{Type: "Div", A: 3},
		Instruction{Type: "Replace", A: 1, B: 9},
		Instruction{Type: "Replace", A: 0, B: 7},
		Instruction{Type: "Oct"},
		Instruction{Type: "Bksp"},
	}

	return inst_list
}

func run_instruction(input int, inst Instruction) int {
	switch inst.Type {
	case "AppendRight": // Multiply
		return (input * 10) + inst.A
	case "Mult": // Multiply
		return input * inst.A
	case "Div": // Divide
		return input / inst.A
	case "Replace":
		inputstr := strconv.Itoa(input)
		inputstr = strings.ReplaceAll(inputstr, strconv.Itoa(inst.A), strconv.Itoa(inst.B))
		result, _ := strconv.Atoi(inputstr)
		return result
	case "Oct": // Convert to octal
		octstr := strconv.FormatInt(int64(input), 8)
		result, _ := strconv.Atoi(octstr)
		return result
	case "Bksp": // Remove rightmost digit (= int divide by 10)
		return input / 10
	}

	return input
}

func test_all_instructions(inputs []int, instructions []Instruction) []int {
	outputs := make([]int, 0)
	for i := range inputs {
		for inst := range instructions {
			output := run_instruction(inputs[i], instructions[inst])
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
	sum :=0
	for j := range input {
		sum += input[j]
	}
	return sum
}

func main() {
	instructions := populate_instructions()
	current := []int{0}
	part1_repetitions := 3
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
