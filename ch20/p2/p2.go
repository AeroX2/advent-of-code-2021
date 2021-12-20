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

func apply_kernel(grid [][]rune, c Coord, apply int) int {
	r := 0
	for ky := -1; ky <= 1; ky++ {
		for kx := -1; kx <= 1; kx++ {
			r <<= 1

			x := c.x + kx
			y := c.y + ky

			if x < 0 || x > len(grid[0])-1 {
				if apply%2 != 0 {
					r |= 1
				}
				continue
			}

			if y < 0 || y > len(grid)-1 {
				if apply%2 != 0 {
					r |= 1
				}
				continue
			}

			if grid[y][x] == '#' {
				r |= 1
			}
		}
	}
	return r
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	split := strings.Split(string(data), "\n\n")
	image_enhance := split[0]

	grid := make([][]rune, 0)
	for _, line := range strings.Split(split[1], "\n") {
		grid = append(grid, []rune(line))
	}

	for apply := 0; apply < 50; apply++ {
		c := '.'
		if image_enhance[0] == '#' && apply%2 != 0 {
			c = '#'
		}

		nz := make([]rune, 0)
		for i := 0; i < len(grid[0]); i++ {
			nz = append(nz, c)
		}
		grid = append([][]rune{nz}, grid...)
		grid = append([][]rune{nz}, grid...)
		grid = append(grid, nz)
		grid = append(grid, nz)
		for i := range grid {
			grid[i] = append([]rune{c}, grid[i]...)
			grid[i] = append([]rune{c}, grid[i]...)
			grid[i] = append(grid[i], c)
			grid[i] = append(grid[i], c)
		}

		new_grid := make([][]rune, len(grid))
		for i := range grid {
			new_grid[i] = make([]rune, len(grid[i]))
			for ii := range new_grid[i] {
				new_grid[i][ii] = '.'
			}
		}

		for y := 0; y < len(grid); y++ {
			for x := 0; x < len(grid[y]); x++ {
				a := 0
				if image_enhance[0] == '#' {
					a = apply
				}
				v := apply_kernel(grid, Coord{x, y}, a)
				if image_enhance[v] == '#' {
					new_grid[y][x] = '#'
				} else {
					new_grid[y][x] = '.'
				}
			}
		}

		grid = new_grid
	}

	count := 0
	for _, line := range grid {
		for _, c := range line {
			if c == '#' {
				count++
			}
		}
	}
	fmt.Println(count)
}
