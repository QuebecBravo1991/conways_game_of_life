package main

import (
	"fmt"
)

func main() {
	width := 5
	height := 5

	grid := make([][]int, height)
	
	for i := range grid {
		grid[i] = make([]int, width)
	}

	for i := range grid {
			fmt.Println(grid[i])
	}
}
