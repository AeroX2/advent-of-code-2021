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

	grid := make(map[Coord]bool, len(lines))
	for _, line := range coords {
		a := strings.Split(line, ",")
		x, err := strconv.Atoi(a[0])
		check(err)
		y, err := strconv.Atoi(a[1])
		check(err)

		grid[Coord{x, y}] = true
	}

	fold := folds[0]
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
		} else if !fold_x && key.y > fold_value {
			delete(grid, key)
			grid[Coord{key.x, -key.y + fold_value*2}] = true
		}
	}

	fmt.Println(len(grid))
}
