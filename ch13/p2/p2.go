package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func max(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

type Coord struct {
	x int
	y int
}

type Grid [][]int

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n\n")
	coords := strings.Split(lines[0], "\n")
	folds := strings.Split(lines[1], "\n")

	max_x, max_y := 0, 0
	grid := make(map[Coord]bool, len(lines))
	for _, line := range coords {
		a := strings.Split(line, ",")
		x, err := strconv.Atoi(a[0])
		check(err)
		y, err := strconv.Atoi(a[1])
		check(err)

		max_x = max(max_x, x)
		max_y = max(max_y, y)
		grid[Coord{x, y}] = true
	}

	for _, fold := range folds {
		a := strings.Split(fold, "=")
		fold_value, err := strconv.Atoi(a[1])
		fold_x := false
		check(err)

		if a[0][len(a[0])-1] == 'x' {
			fold_x = true
		}

		for key := range grid {
			if fold_x && key.x > fold_value {
				delete(grid, key)
				grid[Coord{-key.x + fold_value*2, key.y}] = true
				max_x = fold_value
			} else if !fold_x && key.y > fold_value {
				delete(grid, key)
				grid[Coord{key.x, -key.y + fold_value*2}] = true
				max_y = fold_value
			}
		}
	}

	for y := 0; y < max_y; y++ {
		for x := 0; x < max_x; x++ {
			if (grid[Coord{x, y}]) {
				fmt.Print("#")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
