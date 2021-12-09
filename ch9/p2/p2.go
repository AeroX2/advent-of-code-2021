package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func sna_to_na(s []string) []int {
	r := make([]int, len(s))
	for i, n := range s {
		v, err := strconv.Atoi(n)
		check(err)
		r[i] = v
	}
	return r
}

func v_at_grid(grid [][]int, x int, y int) int {
	if y < 0 || y > len(grid)-1 {
		return 9
	}
	v := grid[y]
	if x < 0 || x > len(v)-1 {
		return 9
	}
	return v[x]
}

type Coord struct {
	x int
	y int
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n")
	grid := make([][]int, len(lines))
	for i, line := range lines {
		grid[i] = sna_to_na(strings.Split(line, ""))
	}

	starting_points := make([]Coord, 0)
	for y, g := range grid {
		for x, v := range g {
			if v_at_grid(grid, x+1, y) > v &&
				v_at_grid(grid, x-1, y) > v &&
				v_at_grid(grid, x, y-1) > v &&
				v_at_grid(grid, x, y+1) > v {
				starting_points = append(starting_points, Coord{x, y})
			}
		}
	}

	seen := make(map[Coord]bool, 0)
	for _, point := range starting_points {
		seen[point] = true
	}

	sizes := make([]int, 0)
	for _, starting_point := range starting_points {
		size := 1
		stack := make([]Coord, 1)
		stack[0] = starting_point

		for len(stack) > 0 {
			n := len(stack) - 1
			cell := stack[n]
			stack = stack[:n]

			directions := [4]Coord{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
			for _, direction := range directions {
				coord := Coord{cell.x + direction.x, cell.y + direction.y}
				if v_at_grid(grid, coord.x, coord.y) != 9 && !seen[coord] {
					seen[coord] = true
					stack = append(stack, coord)
					size += 1
				}
			}
		}
		sizes = append(sizes, size)
	}

	sort.Slice(sizes, func(a, b int) bool {
		return sizes[b] < sizes[a]
	})
	fmt.Println(sizes[0] * sizes[1] * sizes[2])
}
