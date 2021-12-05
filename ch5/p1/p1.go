package main

import (
	"fmt"
	"os"
	"regexp"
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

type Line struct {
	c1 Coord
	c2 Coord
}

func (line Line) sort() (int, int, int, int) {
	mx1, mx2 := line.c1.x, line.c2.x
	if line.c1.x > line.c2.x {
		mx1, mx2 = line.c2.x, line.c1.x
	}

	my1, my2 := line.c1.y, line.c2.y
	if line.c1.y > line.c2.y {
		my1, my2 = line.c2.y, line.c1.y
	}

	return mx1, mx2, my1, my2
}

func (line1 Line) overlap(line2 Line) []Coord {
	points := make([]Coord, 0)

	mx1, mx2, my1, my2 := line1.sort()
	mx11, mx22, my11, my22 := line2.sort()

	for x := mx1; x <= mx2; x++ {
		if x >= mx11 && x <= mx22 &&
			my1 >= my11 && my1 <= my22 {
			// if true {
			points = append(points, Coord{x, my1})
		}
	}

	for y := my1; y <= my2; y++ {
		if mx1 >= mx11 && mx1 <= mx22 &&
			y >= my11 && y <= my22 {
			// if true {
			points = append(points, Coord{mx1, y})
		}
	}

	return points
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

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	dlines := strings.Split(string(data), "\n")
	lines := make([]Line, 0)
	for _, line := range dlines {
		re := regexp.MustCompile("([0-9]+),([0-9]+) -> ([0-9]+),([0-9]+)")
		m := re.FindStringSubmatch(line)
		c := sna_to_na(m[1:])
		coord1 := Coord{c[0], c[1]}
		coord2 := Coord{c[2], c[3]}

		if coord1.x == coord2.x ||
			coord1.y == coord2.y {
			lines = append(lines, Line{coord1, coord2})
		}
	}

	overlap_points_grid := make(map[Coord]bool, 0)
	for _, line1 := range lines {
		for _, line2 := range lines {
			if line1 == line2 {
				continue
			}

			overlap_points := line1.overlap(line2)
			for _, coord := range overlap_points {
				overlap_points_grid[coord] = true
			}
		}
	}

	fmt.Println(len(overlap_points_grid))
}
