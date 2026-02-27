package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	width := 5
	height := 5

	grid := generate_grid(width, height)
	
	for i := range [5]int{} {
		print_grid(grid, i)
		time.Sleep(500 * time.Millisecond)
	}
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

func print_grid(grid [][]int) {
	for i := range grid {
			fmt.Println(grid[i])
	}
}
