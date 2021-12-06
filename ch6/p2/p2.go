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

type Fish struct {
	count   int
	delayed int
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	line := strings.Split(string(data), ",")
	initial_fish := sna_to_na(line)
	fishes := make(map[int]Fish, 8)
	for _, fish := range initial_fish {
		fishes[fish] = Fish{fishes[fish].count + 1, 0}
	}

	for day := 0; day < 256; day++ {
		school := fishes[day%7]

		a := (day + 3) % 7
		b := (day + 2) % 7
		fishes[a] = Fish{fishes[a].count + fishes[a].delayed, 0}
		fishes[b] = Fish{fishes[b].count, school.count}
	}

	total_count := 0
	for _, fish := range fishes {
		total_count += fish.count + fish.delayed
	}
	fmt.Println(total_count)
}
