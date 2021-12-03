package main

import (
	"errors"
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

func find_valid(values []int64, bitcount int, highest bool) int64 {
	valids := values
	for i := bitcount - 1; i >= 0; i-- {
		ones := make([]int64, 0)
		zeros := make([]int64, 0)
		for _, v := range valids {
			if (v>>i)&1 == 1 {
				ones = append(ones, v)
			} else {
				zeros = append(zeros, v)
			}
		}

		if (highest && len(ones) >= len(zeros)) ||
			(!highest && len(zeros) > len(ones)) {
			valids = ones
		} else {
			valids = zeros
		}

		// for _, v := range valids {
		// 	fmt.Println(strconv.FormatUint(uint64(v), 2))
		// }
		// fmt.Println()

		if len(valids) == 1 {
			return valids[0]
		}
	}
	panic(errors.New("Agghhh"))
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n")

	bitcount := len(lines[0])

	values := make([]int64, len(lines))
	for i, line := range lines {
		v, err := strconv.ParseInt(line, 2, 64)
		check(err)
		values[i] = v
	}

	oxygen := find_valid(values, bitcount, true)
	co2 := find_valid(values, bitcount, false)
	fmt.Println(oxygen)
	fmt.Println(co2)
	fmt.Println(oxygen * co2)
}
