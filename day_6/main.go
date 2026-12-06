package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func in_grid(val int, grid [][]int) bool {
	for i := range grid {
		if slices.Contains(grid[i], val) {
			return true
		}
	}

	return false
}

func find_in_grid(val int, grid [][]int) (int, int) {
	for i := range grid {
		for j := range grid {
			if grid[i][j] == val {
				return j, i
			}
		}
	}

	return -1, -1
}

func flip_grid(grid [][]int) [][]int {
	new_grid := make([][]int, len(grid))
	for i := range grid {
		row := make([]int, len(grid))
		for j := range row {
			row[len(grid)-j-1] = grid[i][j]
		}
		new_grid[i] = row
	}
	return new_grid
}

func rotate_grid(grid [][]int) [][]int {
	new_grid := make([][]int, len(grid))
	for i := range new_grid {
		new_grid[i] = make([]int, len(grid))
	}

	for i := range new_grid {
		for j := range new_grid[i] {
			new_grid[i][j] = grid[len(grid)-j-1][i]
		}
	}
	return new_grid
}

func main() {
	file, ferr := os.Open("./d6input.txt")
	if ferr != nil {
		panic(ferr)
	}

	scanner := bufio.NewScanner(file)

	if scanner.Err() != nil {
		panic(scanner.Err())
	}

	light_list := make(map[int][]int, 0)

	for scanner.Scan() {
		line := scanner.Text()
		split_line := strings.Split(line, "-")
		split_connections := strings.Split(split_line[1], ",")

		split_con_int := make([]int, 0)
		for i := range split_connections {
			con_int, _ := strconv.Atoi(split_connections[i])
			split_con_int = append(split_con_int, con_int)
		}

		light, _ := strconv.Atoi(split_line[0])
		light_list[light] = split_con_int

	}

	// Make all connections symmetrical
	for light, connections := range light_list {
		for i := range connections {
			if !slices.Contains(light_list[connections[i]], light) {
				light_list[connections[i]] = append(light_list[connections[i]], light)
			}
		}
	}

	// Find a corner

	corner := 0
	for light := range light_list {
		if len(light_list[light]) == 2 {
			corner = light
			break
		}
	}

	grid_size := int(math.Sqrt(float64(len(light_list))))
	grid := make([][]int, grid_size)

	row := make([]int, grid_size)
	row[0] = corner

	// Top row
	for x := 1; x < grid_size; x++ {
		prev_connections := light_list[row[x-1]]
		for i := range prev_connections {
			if len(light_list[prev_connections[i]]) < 4 && !slices.Contains(row, prev_connections[i]) {
				row[x] = prev_connections[i]
				break
			}
		}
	}

	grid[0] = row

	// All other rows
	for y := 1; y < grid_size; y++ {
		row = make([]int, grid_size)
		// Find first cell - it's the only cell connected to the first cell in the previous row that hasn't been used yet
		above_connections := light_list[grid[y-1][0]]
		for i := range above_connections {
			new_light := above_connections[i]
			if !in_grid(new_light, grid) {
				row[0] = new_light
				break
			}
		}

		// For the rest of the cells, it's the only cell that's connected to both the previous cell and the cell above.
		for x := 1; x < grid_size; x++ {
			above_connections := light_list[grid[y-1][x]]
			prev_connections := light_list[row[x-1]]
			for i := range prev_connections {
				new_light := prev_connections[i]
				if slices.Contains(above_connections, new_light) && !in_grid(new_light, grid) {
					row[x] = new_light
					break
				}
			}
		}

		grid[y] = row
	}

	// Part 2 coords
	p1x, p1y := 47, 30
	p2x, p2y := 29, 59
	p3x, p3y := 56, 35

	x, y := 0, 0

	for i := 1; ; i++ {
		g1x, g1y := find_in_grid(1, grid)
		g2x, g2y := find_in_grid(2, grid)
		g3x, g3y := find_in_grid(3, grid)

		d1x, d1y := p1x-g1x, p1y-g1y
		d2x, d2y := p2x-g2x, p2y-g2y
		d3x, d3y := p3x-g3x, p3y-g3y

		// Check if it's the correct orientation
		if d1x == d2x && d2x == d3x && d1y == d2y && d2y == d3y {
			x, y = find_in_grid(2026, grid)
			x += d1x
			y += d1y
			break
		}
		// After 3 rotations flip the grip
		if i%4 == 0 {
			grid = flip_grid(grid)
		}
		grid = rotate_grid(grid)

	}

	fmt.Println("Part 1:", grid[grid_size/2][grid_size/2])
	fmt.Println(fmt.Sprintf("Part 2: %d,%d", x, y))
}
