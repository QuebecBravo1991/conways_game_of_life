package main

import (
	"fmt"
	"math/rand"
)

func main() {
	r := rand.New(rand.NewSource(1))

	width := 5
	height := 5

	grid := make([][]int, height)
	
	for i := range grid {
		grid[i] = make([]int, width)
	}
	
	for i := range grid {
		for j := range grid[i] {
			grid[i][j] = r.Intn(2)
		}
	}

	for i := range grid {
			fmt.Println(grid[i])
	}
}
