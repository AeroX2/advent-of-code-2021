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

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)
	lines := strings.Split(string(data), "\n")

	count := 0
	previousDepth, err := strconv.Atoi(lines[0])
	check(err)

	for _, line := range lines[1:] {
		depth, err := strconv.Atoi(line)
		check(err)

		if depth > previousDepth {
			count++
		}
		previousDepth = depth
	}
	fmt.Println(count)
}
