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

type Vector struct {
	x int
	y int
}

// Check if a value is in the grid
func in_grid(val int, grid [][]int) bool {
	for i := range grid {
		if slices.Contains(grid[i], val) {
			return true
		}
	}

	return false
}

// Return the coordinates of a value in the grid
func find_in_grid(val int, grid [][]int) Vector {
	for i := range grid {
		for j := range grid {
			if grid[i][j] == val {
				return Vector{j, i}
			}
		}
	}

	return Vector{-1, -1}
}

// Flip the grip (on the x axis)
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

// Rotate the grid (clockwise)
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

	// A map of all the connections
	light_list := make(map[int][]int, 0)

	for scanner.Scan() {
		line := scanner.Text()
		split_line := strings.Split(line, "-")
		split_connections := strings.Split(split_line[1], ",")

		// convet the light# to int
		light, _ := strconv.Atoi(split_line[0])

		// convert connections to ints
		connections_int := make([]int, 0)
		for i := range split_connections {
			con_int, _ := strconv.Atoi(split_connections[i])
			connections_int = append(connections_int, con_int)
		}

		light_list[light] = connections_int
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
	p1 := Vector{x: 47, y: 30}
	p2 := Vector{x: 29, y: 59}
	p3 := Vector{x: 56, y: 35}

	p2026 := Vector{x: 0, y: 0}

	for i := 1; ; i++ {
		// Find the points in the grid
		g1 := find_in_grid(1, grid)
		g2 := find_in_grid(2, grid)
		g3 := find_in_grid(3, grid)

		// The distance from where the points should be and where they are
		d1 := Vector{p1.x - g1.x, p1.y - g1.y}
		d2 := Vector{p2.x - g2.x, p2.y - g2.y}
		d3 := Vector{p3.x - g3.x, p3.y - g3.y}

		// If the distances are the same for all three points, we found the correct orientation
		if d1 == d2 && d2 == d3 {
			p2026 = find_in_grid(2026, grid)
			p2026.x += d1.x
			p2026.y += d1.y
			break
		}
		// After 3 rotations flip the grip
		if i == 4 {
			grid = flip_grid(grid)
		}
		grid = rotate_grid(grid)

		if i == 8 {
			panic("No correct orientation found")
		}
	}

	fmt.Println("Part 1:", grid[grid_size/2][grid_size/2])
	fmt.Printf("Part 2: %d,%d\n", p2026.x, p2026.y)
}
