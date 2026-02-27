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
	
	for i := 0; i < num_cycles; i++ {
		cycle(grid, i)
		time.Sleep(250 * time.Millisecond)
	}
}

func cycle(grid [][]int, cycle_num int) {
	sim_cycle()
	print_grid(grid, cycle_num)
}

func sim_cycle() {
}

func generate_grid(h int, w int) [][]int {
	r := rand.New(rand.NewSource(1))

	new_grid := make([][]int, h)
	
	for i := range new_grid {
		new_grid[i] = make([]int, w)
	}
	
	for i := range new_grid {
		for j := range new_grid[i] {
			new_grid[i][j] = r.Intn(2)
		}
	}

	return new_grid
}

func print_grid(grid [][]int, cycle_num int) {
	fmt.Print("\033[s")
	
	for i := range grid {
			fmt.Println(grid[i])
	}
	
	fmt.Println("Cycle:", cycle_num)
	fmt.Print("\033[u")
}
