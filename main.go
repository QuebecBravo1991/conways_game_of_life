package main

import (
	"fmt"
	"math/rand"
	"time"
	"strings"
)

func main() {
	width := 100
	height := 100

	num_cycles := 100

	grid := generate_grid(width, height)
	randomize_grid(grid)

	for i := 0; i < num_cycles; i++ {
		print_grid(grid, i)
		grid = sim_cycle(grid)
		time.Sleep(75 * time.Millisecond)
	}
}

func sim_cycle(grid [][]int) [][]int {
	new_grid := generate_grid(len(grid), len(grid[0]))

	for y := range grid {
		for x := range grid[y] {
			num_neighbor := get_num_neighbor(grid, y, x)

			if grid[y][x] == 1 {
				if num_neighbor < 2 {
					new_grid[y][x] = 0
				} else if num_neighbor >= 2 && num_neighbor <= 3 {
					new_grid[y][x] = 1
				} else if num_neighbor > 3 {
					new_grid[y][x] = 0
				}
			} else if num_neighbor == 3 {
				new_grid[y][x] = 1
			}
		}
	}
	return new_grid
}

func get_num_neighbor(grid [][]int, y int, x int) int {
	count := 0

	if y-1 >= 0 {
		if grid[y-1][x] == 1 {
			count++
		}
		if x-1 >= 0 && grid[y-1][x-1] == 1 {
			count++
		}
		if x+1 < len(grid[y-1]) && grid[y-1][x+1] == 1 {
			count++
		}
	}

	if y+1 < len(grid) {
		if grid[y+1][x] == 1 {
			count++
		}
		if x-1 >= 0 && grid[y+1][x-1] == 1 {
			count++
		}
		if x+1 < len(grid[y+1]) && grid[y+1][x+1] == 1 {
			count++
		}
	}

	if x-1 >= 0 && grid[y][x-1] == 1 {
		count++
	}
	if x+1 < len(grid[y]) && grid[y][x+1] == 1 {
		count++
	}

	return count
}

func generate_grid(h int, w int) [][]int {
	new_grid := make([][]int, h)

	for i := range new_grid {
		new_grid[i] = make([]int, w)
	}

	return new_grid
}

func randomize_grid(grid [][]int) {
	for i := range grid {
		for j := range grid[i] {
			grid[i][j] = rand.Intn(2)
		}
	}
}

func print_grid(grid [][]int, cycle_num int) {
	var b strings.Builder
	fmt.Print("\033[H")

	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == 1 {
				b.WriteString("\033[32m\u2588\033[0m")
			} else {

				b.WriteString("\033[31m\u2588\033[0m")
			}
		}
		b.WriteString("\n")
	}
	fmt.Println("%s\nCycle: %d\n", b.String(), cycle_num)
}
