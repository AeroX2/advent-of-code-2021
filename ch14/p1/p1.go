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

	polymer := initial_polymer
	for step := 0; step < 10; step++ {
		new_polymer := make([]string, 0)
		for i, chemical := range polymer {
			new_polymer = append(new_polymer, chemical)
			if i+1 < len(polymer) {
				pair := chemical + polymer[i+1]
				if v, ok := rules[pair]; ok {
					new_polymer = append(new_polymer, v)
				}
			}
		}
		polymer = new_polymer

		pairs := make(map[string]int, 0)
		for i := 0; i < len(polymer)-1; i++ {
			pair := polymer[i] + polymer[i+1]
			pairs[pair] += 1
		}
		fmt.Println(pairs)
	}

	elements := make(map[string]int, 0)
	for _, c := range polymer {
		elements[c] += 1
	}

	var min_c, min_v = "", 10000
	var max_c, max_v = "", 0
	for k, v := range elements {
		if v < min_v {
			min_v = v
			min_c = k
		}

		if v > max_v {
			max_v = v
			max_c = k
		}
	}
	fmt.Println(min_c, max_c, min_v, max_v)
	fmt.Println(max_v - min_v)
}
