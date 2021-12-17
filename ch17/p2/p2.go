package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	exp := regexp.MustCompile("target area: x=(-?[0-9]+)..(-?[0-9]+), y=(-?[0-9]+)..(-?[0-9]+)")
	matches := exp.FindStringSubmatch(string(data))

	min_target_x, err := strconv.Atoi(matches[1])
	check(err)
	max_target_x, err := strconv.Atoi(matches[2])
	check(err)
	min_target_y, err := strconv.Atoi(matches[3])
	check(err)
	max_target_y, err := strconv.Atoi(matches[4])
	check(err)

	type Coord struct {
		x int
		y int
	}

	velocities := make([]Coord, 0)
	for ivx := 1; ivx < 1000; ivx++ {
		for ivy := -1000; ivy < 1000; ivy++ {

			x, y, vx, vy := 0, 0, ivx, ivy
			for x <= max_target_x && y >= min_target_y {
				x += vx
				y += vy

				if x >= min_target_x && x <= max_target_x &&
					y >= min_target_y && y <= max_target_y {
					velocities = append(velocities, Coord{ivx, ivy})
					break
				}

				if vx > 0 {
					vx--
				} else if vx < 0 {
					vx++
				}

				vy--

			}
		}
	}
	fmt.Println(len(velocities))
}
