package main

import (
	"fmt"
	"os"
)

func count_grid_squares(forest [][]bool) int {
	max_rows := len(forest)
	max_cols := len(forest[0])

	count_squares := 0
	for y := 0; y < (max_rows - 1); y++ {
		for x := 0; x < (max_cols - 1); x++ {
			if !forest[y][x] {
				continue
			}

			// Ok, we found a tree. Is there another tree to its right (on the same row)?

			for xx := x + 1; xx < max_cols; xx++ {
				if !forest[y][xx] {
					continue
				}

				// Ok, we found a pair of trees. Is there a square?

				edge_length := xx - x

				yy := y + edge_length

				if y+edge_length >= max_rows {
					continue
				}

				if forest[yy][x] && forest[yy][xx] {
					count_squares += 1
				}
			}
		}
	}

	return count_squares
}

func count_all_squares(forest [][]bool) int {
	max_rows := len(forest)
	max_cols := len(forest[0])

	count_squares := 0

	// Method - check from the top left corner of the grid. For every cell containing a tree (#), see if it's the top left
	// corner of a square. The top left corner being defined as the leftmost corner in the topmost row of the square.
	// Note that a cell may be the top left corner of multiple squares.

	for y := 0; y < (max_rows - 1); y++ {
		for x := 0; x < (max_cols - 1); x++ {
			if !forest[y][x] {
				continue
			}

			// Ok, we found a tree. Is there another tree to its right (same row or below)?

			for yy := y; yy < max_rows; yy++ {
				for xx := x + 1; xx < max_cols; xx++ {
					if yy == y && xx == x {
						continue
					}
					if !forest[yy][xx] {
						continue
					}

					// Ok, we found a pair of trees. Is there a square?
					// Note that the two points we found are (x,y) and (xx,yy), and they always form the top edge of the
					// square (which potentially is its top-right edge if the square was rotated). We need the two points
					// on the bottom left edge.

					edge_x_delta := xx - x
					edge_y_delta := yy - y

					// Don't look outside the grid (split into multiple checks for readability)
					if y+edge_x_delta >= max_rows || x-edge_y_delta >= max_cols {
						continue
					}

					if y+edge_x_delta < 0 || x-edge_y_delta < 0 {
						continue
					}

					if yy+edge_x_delta >= max_rows || xx-edge_y_delta >= max_cols {
						continue
					}

					if yy+edge_x_delta < 0 || xx-edge_y_delta < 0 {
						continue
					}

					// Check the two cells that would form the bottom left edge
					if forest[y+edge_x_delta][x-edge_y_delta] && forest[yy+edge_x_delta][xx-edge_y_delta] {
						count_squares += 1
					}
				}
			}
		}
	}
	return count_squares
}

func main() {
	input, ferr := os.ReadFile("./d3input.txt")
	if ferr != nil {
		panic(ferr)
	}

	forest := make([][]bool, 0)
	forest_row := make([]bool, 0)

	for i := range input {
		if input[i] == '\n' {
			forest = append(forest, forest_row)
			forest_row = make([]bool, 0)
		} else if input[i] == '.' {
			forest_row = append(forest_row, false)
		} else if input[i] == '#' {
			forest_row = append(forest_row, true)
		}
	}

	// Part 1
	grid_squares := count_grid_squares(forest)

	// Part 2
	rotated_squares := count_all_squares(forest)

	fmt.Println("Part 1:", grid_squares)

	fmt.Println("Part 2:", rotated_squares)

}
