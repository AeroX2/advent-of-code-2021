package main

import (
	"fmt"
	"os"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

type Coord struct {
	x int
	y int
}

type Grid [][]int

type Octopus struct {
	c Coord
	v int
}

func (grid Grid) exists(x int, y int) bool {
	if y < 0 || y > len(grid)-1 {
		return false
	}
	v := grid[y]
	if x < 0 || x > len(v)-1 {
		return false
	}
	return true
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n")

	grid := make(Grid, len(lines))
	for i, line := range lines {
		octopi := make([]int, len(line))
		for ii, c := range line {
			octopi[ii] = int(c - '0')
		}
		grid[i] = octopi
	}

	flashes := 0
	directions := [8]Coord{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, -1}, {1, -1}, {-1, 1}}
	for step := 0; step < 100; step++ {

		stack := make([]Coord, 0)
		for y := range grid {
			for x := range grid[0] {
				stack = append(stack, Coord{x, y})
			}
		}

		flashed := make(map[Coord]bool)
		for len(stack) > 0 {
			n := len(stack) - 1
			c := stack[n]
			stack = stack[:n]

			if !flashed[c] {
				grid[c.y][c.x] += 1
			}

			if grid[c.y][c.x] > 9 {
				flashes += 1
				flashed[c] = true
				grid[c.y][c.x] = 0

				for _, direction := range directions {
					x, y := c.x+direction.x, c.y+direction.y
					if grid.exists(x, y) {
						stack = append(stack, Coord{x, y})
					}
				}
			}
		}

		// for y := range grid {
		// 	for x := range grid[0] {
		// 		fmt.Print(grid[y][x])
		// 	}
		// 	fmt.Println()
		// }
		// fmt.Println()
	}
	fmt.Println(flashes)
}
