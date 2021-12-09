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
		return 100
	}
	v := grid[y]
	if x < 0 || x > len(v)-1 {
		return 100
	}
	return v[x]
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n")
	grid := make([][]int, len(lines))
	for i, line := range lines {
		grid[i] = sna_to_na(strings.Split(line, ""))
	}

	count := 0
	for y, g := range grid {
		for x, v := range g {
			if v_at_grid(grid, x+1, y) > v &&
				v_at_grid(grid, x-1, y) > v &&
				v_at_grid(grid, x, y-1) > v &&
				v_at_grid(grid, x, y+1) > v {
				count += v + 1
				fmt.Println(x, y, v)
			}
		}
	}
	fmt.Println(count)
}
