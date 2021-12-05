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

func (line Line) points() []Coord {
	points := make([]Coord, 0)

	mx1, mx2, my1, my2 := line.sort()
	l1_diagonal := mx1 != mx2 && my1 != my2

	if !l1_diagonal {
		if mx1 != mx2 {
			for x := mx1; x <= mx2; x++ {
				points = append(points, Coord{x, my1})
			}
		} else {
			for y := my1; y <= my2; y++ {
				points = append(points, Coord{mx1, y})
			}
		}
	} else {
		//Diagonals
		if (line.c1.y-line.c2.y)/(line.c1.x-line.c2.x) >= 1 {
			for i := 0; i <= mx2-mx1; i++ {
				points = append(points, Coord{mx1 + i, my1 + i})
			}
		} else {
			for i := 0; i <= mx2-mx1; i++ {
				points = append(points, Coord{mx2 - i, my1 + i})
			}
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

		lines = append(lines, Line{coord1, coord2})
	}

	overlap_points_grid := make(map[Coord]int, 0)
	for _, line1 := range lines {
		points := line1.points()
		for _, coord := range points {
			overlap_points_grid[coord] += 1
		}
	}

	// for y := 0; y < 10; y++ {
	// 	for x := 0; x < 10; x++ {
	// 		if _, ok := overlap_points_grid[Coord{x, y}]; ok {
	// 			fmt.Print("X")
	// 		} else {
	// 			fmt.Print(".")
	// 		}
	// 	}
	// 	fmt.Println()
	// }
	count := 0
	for _, point := range overlap_points_grid {
		if point > 1 {
			count++
		}
	}
	fmt.Println(count)
}
