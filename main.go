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

	grid := randomize_grid(generate_grid(width, height))
	
	for i := 0; i < num_cycles; i++ {
		cycle(grid, i)
		time.Sleep(250 * time.Millisecond)
	}
}

func cycle(grid [][]int, cycle_num int) {
	// grid = sim_cycle()
	print_grid(grid, cycle_num)
}

// func sim_cycle(grid [][]int) {
// 	new_grid = make([][]int, h)
//
// }

func generate_grid(h int, w int) [][]int {
	new_grid := make([][]int, h)
	
	for i := range new_grid {
		new_grid[i] = make([]int, w)
	}
	
	return new_grid
}

func randomize_grid(grid [][]int) [][]int {
	r := rand.New(rand.NewSource(1))
	
	for i := range grid {
		for j := range grid[i] {
			grid[i][j] = r.Intn(2)
		}
	}

	return grid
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
