package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	width := 5
	height := 5

	num_cycles := 10

	grid := generate_grid(width, height)
	randomize_grid(grid)
	
	for i := 0; i < num_cycles; i++ {
		cycle(grid, i)
		time.Sleep(250 * time.Millisecond)
	}
}

func cycle(grid [][]int, cycle_num int) {
	print_grid(grid, cycle_num)
	sim_cycle(grid)
}

// Rules:
//
// Underpopulation
//
// Alive cell with < 2 neighbors → dies
//
// Survival
//
// Alive cell with 2 or 3 neighbors → lives
//
// Overpopulation
//
// Alive cell with > 3 neighbors → dies
//
// Reproduction
//
// Dead cell with exactly 3 neighbors → becomes alive

func sim_cycle(grid [][]int) {
	// new_grid := generate_grid(len(grid), len(grid[0]))
	
	for y := range grid {
		for x := range grid[y] {
			// num_neighbor = get_num_neighbor(grid, y, x)
		}
	}
}

func get_num_neighbor(grid [][]int, y int, x int) int {
	count := 0

	if y - 1 >= 0 {
		if grid[y - 1][x] == 1 {
			count ++
		} 
		if x - 1 >= 0 && grid[y - 1][x - 1] == 1 {
			count ++	
		}
		if x + 1 < len(grid[y - 1]) && grid[y - 1][x + 1] == 1 {
			count ++
		}
	}

	if y + 1 < len(grid) {
		if grid[y + 1][x] == 1 {
			count ++
		} 
		if x - 1 >= 0 && grid[y + 1][x - 1] == 1 {
			count ++	
		}
		if x + 1 < len(grid[y + 1]) && grid[y + 1][x + 1] == 1 {
			count ++
		}
	}

	if x - 1 >= 0 && grid[y][x - 1] == 1 {
		count ++	
	}
	if x + 1 < len(grid[y]) && grid[y][x + 1] == 1 {
		count ++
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
	r := rand.New(rand.NewSource(1))
	
	for i := range grid {
		for j := range grid[i] {
			grid[i][j] = r.Intn(2)
		}
	}
}

func print_grid(grid [][]int, cycle_num int) {
	fmt.Print("\033[s")
	
	for i := range grid {
		for j := range grid[i] {
			if grid[i][j] == 1 {
				fmt.Printf("\033[32m%d\033[0m ", grid[i][j])
			} else {

				fmt.Printf("\033[31m%d\033[0m ", grid[i][j])
			}
		}
		fmt.Println()
	}
	
	fmt.Println("Cycle:", cycle_num)
	fmt.Print("\033[u")
}
