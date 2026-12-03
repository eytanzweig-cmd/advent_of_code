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

					edge_x_delta := xx - x
					edge_y_delta := yy - y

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

					if forest[y+edge_x_delta][x-edge_y_delta] && forest[yy+edge_x_delta][xx-edge_y_delta] {
						//fmt.Println(y+1, x+1, ";", yy+1, xx+1, ";", y+edge_x_delta+1, x-edge_y_delta+1, ";", yy+edge_x_delta+1, xx-edge_y_delta+1)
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
