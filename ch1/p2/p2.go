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
	depths := make([]int, len(lines))
	for i, line := range lines {
		depths[i], err = strconv.Atoi(line)
		check(err)
	}

	previousDepthSum := depths[0] + depths[1] + depths[2]

	count := 0
	for i, depth := range depths[3:] {
		depthSum := previousDepthSum + depth - depths[i]
		if depthSum > previousDepthSum {
			count++
		}
		previousDepthSum = depthSum
	}
	fmt.Println(count)
}
