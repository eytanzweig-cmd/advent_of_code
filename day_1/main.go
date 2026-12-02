package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func find_max(m map[int]int, exclude []int) int {
	max_val := 0
	max_key := 0

	for k, v := range m {
		if v > max_val && !slices.Contains(exclude, k) {
			max_val = v
			max_key = k
		}
	}

	return max_key
}

func find_min(m map[int]int, exclude []int) int {
	min_val := 9999
	min_key := 0

	for k, v := range m {
		if v < min_val && !slices.Contains(exclude, k) {
			min_val = v
			min_key = k
		}
	}

	return min_key
}

func main() {
	file, ferr := os.Open("./d1input.txt")
	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	if scanner.Err() != nil {
		panic(scanner.Err())
	}
	num_freq := make(map[int]int)

	for scanner.Scan() {
		line := scanner.Text()
		i, ierr := strconv.Atoi(line)
		if ierr != nil {
			panic(ierr)
		}

		num_freq[i]++
	}

	// This is ugly, but it works

	exclude := make([]int, 0)
	max1 := find_max(num_freq, exclude)
	exclude = append(exclude, max1)
	max2 := find_max(num_freq, exclude)
	exclude = append(exclude, max2)
	max3 := find_max(num_freq, exclude)

	min1 := find_min(num_freq, exclude)
	exclude = append(exclude, min1)
	min2 := find_min(num_freq, exclude)
	exclude = append(exclude, min2)
	min3 := find_min(num_freq, exclude)

	fmt.Println(max1, max2, max3, max1*max2*max3)
	fmt.Println(min1, min2, min3, min1*min2*min3)

}
