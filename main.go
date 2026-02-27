package main

import "fmt"

func main() {
	width := 5
	height := 5

	grid := make([][]int, height)
	
	for i := range grid {
		grid[i] = make([]int, width)
	}

	fmt.Println(grid)
}
