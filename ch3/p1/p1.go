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

	bitcount := len(lines[0])
	first_number, err := strconv.ParseInt(lines[0], 2, bitcount)
	check(err)

	counts := make([]int64, bitcount)
	for i := 0; i < bitcount; i++ {
		counts[i] = (first_number >> i) & 1
	}

	for _, line := range lines {
		number, err := strconv.ParseInt(line, 2, 64)
		check(err)

		for i := 0; i < bitcount; i++ {
			counts[i] += (number >> i) & 1
		}
	}

	gamma := 0
	for i, v := range counts {
		if int(v) > len(lines)/2 {
			gamma |= 1 << i
		}
	}
	epsilon := ^gamma & ((1 << bitcount) - 1)
	fmt.Println(gamma * epsilon)
}
