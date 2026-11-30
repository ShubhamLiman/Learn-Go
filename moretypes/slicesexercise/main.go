package main

import "golang.org/x/tour/pic"

func Pic(dx, dy int) [][]uint8 {
	grid := make([][]uint8, dy)
	for y := range grid {
		grid[y] = make([]uint8, dx)
		for x := range grid[y] {
			grid[y][x] = uint8((x * y) / 2) //change this to see more patterns and colors
		}
	}
	return grid

}

func main() {
	pic.Show(Pic)
}
