package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func find_min_instructions(label string) int {
	labelArray := strings.Split(label, "")

	// Add some padding
	for range label {
		labelArray = append(labelArray, "?")
	}

	for test_length := 1; test_length < len(label); test_length++ {

		bad := false

		for letter := 0; letter < test_length; letter++ {
			char := labelArray[letter]

			for rep := 0; rep < (len(labelArray) / test_length); rep++ {
				check_char := labelArray[letter+(test_length*rep)]
				if char == "?" {
					char = check_char
					continue
				}
				if check_char != "?" && check_char != char {
					bad = true
					break
				}
			}
			if bad {
				break
			}
		}
		if !bad {
			return test_length
		}
	}

	return len(label)
}

func main() {
	file, ferr := os.Open("./d4input.txt")
	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	sum := 0
	var big_label strings.Builder

	for scanner.Scan() {
		line := scanner.Text()
		big_label.WriteString(line)
		sum += find_min_instructions(line)
	}

	fmt.Println("Part 1:", sum)
	fmt.Println("Part 2:", find_min_instructions(big_label.String()))
}
