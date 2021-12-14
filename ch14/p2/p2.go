package main

import (
	"fmt"
	"os"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func main() {
	data, err := os.ReadFile("../example1.txt")
	check(err)

	lines := strings.Split(string(data), "\n\n")
	initial_polymer := strings.Split(lines[0], "")

	rules := make(map[string]string, 0)
	rules_l := strings.Split(lines[1], "\n")
	for _, rule := range rules_l {
		v := strings.Split(rule, " -> ")
		pair := v[0]
		insertion := v[1]
		rules[pair] = insertion
	}

	pairs := make(map[string]int, 0)
	for i := 0; i < len(initial_polymer)-1; i++ {
		pair := initial_polymer[i] + initial_polymer[i+1]
		pairs[pair] += 1
	}

	for step := 0; step < 40; step++ {
		new_pairs := make(map[string]int, 0)

		for pair, v2 := range pairs {
			if v, ok := rules[pair]; ok && v2 > 0 {
				a := string(pair[0]) + v
				b := v + string(pair[1])

				new_pairs[a] += v2
				new_pairs[b] += v2
			}
		}

		pairs = new_pairs
	}

	keys := make(map[string]int, 0)
	for k, v := range pairs {
		keys[string(k[0])] += v
		keys[string(k[1])] += v
	}
	keys[initial_polymer[0]] += 1
	keys[initial_polymer[len(initial_polymer)-1]] += 1

	min_v, max_v := -1, -1
	for _, v := range keys {
		if v < min_v || min_v == -1 {
			min_v = v
		}

		if v > max_v || max_v == -1 {
			max_v = v
		}
	}
	fmt.Println(max_v/2 - min_v/2)
}
