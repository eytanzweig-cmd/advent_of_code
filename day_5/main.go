package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
)

type Instruction struct {
	Type string
	A    int
	B    int
}

// Parse the input for instructions as defined in the puzzle
func populate_instructions() []Instruction {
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
				inst_strings = append(inst_strings,"")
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
	inst_list := []Instruction{
		Instruction{Type: "DoNothing"},
	}

	for i := range inst_strings {
		if len(inst_strings[i]) == 1 {
			val, ok := strconv.Atoi(string(inst_strings[i][0]))
			if ok == nil {
				inst_list = append(inst_list,Instruction{Type: "AppendRight", A: val})
			}
		}
		if inst_strings[i] == "bksp" {
			inst_list = append(inst_list,Instruction{Type: "Bksp"})
		}
		if inst_strings[i] == "oct" {
			inst_list = append(inst_list,Instruction{Type: "Oct"})
		}
		if rune(inst_strings[i][0]) == '*' {
			val, _ := strconv.Atoi(string(inst_strings[i][1]))
			inst_list = append(inst_list,Instruction{Type: "Mult", A: val})
		}
		if rune(inst_strings[i][0]) == '/' {
			val, _ := strconv.Atoi(string(inst_strings[i][1]))
			inst_list = append(inst_list,Instruction{Type: "Div", A: val})
		}
		if strings.Contains(inst_strings[i],"->") {
			valA, _ := strconv.Atoi(string(inst_strings[i][0]))
			valB, _ := strconv.Atoi(string(inst_strings[i][3]))
			inst_list = append(inst_list,Instruction{Type: "Replace", A: valA, B: valB})
		}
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
	case "DoNothing":
		return input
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
