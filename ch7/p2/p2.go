package main

import (
	"fmt"
	"math"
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

func min(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	line := strings.Split(string(data), ",")
	crabs := sna_to_na(line)

	max_crab := crabs[0]
	for _, crab := range crabs {
		max_crab = max(max_crab, crab)
	}

	lowest := math.MaxInt
	for line := 0; line <= max_crab; line++ {
		total := 0
		for _, crab := range crabs {
			n := abs(crab-line) + 1
			total += (n * (n - 1)) / 2
		}
		lowest = min(lowest, total)
	}
	fmt.Println(lowest)
}
