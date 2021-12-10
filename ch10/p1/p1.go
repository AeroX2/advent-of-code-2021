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
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n")

	count := 0

	score := make(map[rune]int, 0)
	score[')'] = 3
	score[']'] = 57
	score['}'] = 1197
	score['>'] = 25137

	closing := make(map[rune]rune, 0)
	closing[')'] = '('
	closing[']'] = '['
	closing['>'] = '<'
	closing['}'] = '{'

	for _, line := range lines {
		s := make([]rune, 0)
	outer:
		for _, c := range line {
			for _, v := range closing {
				if v == c {
					s = append(s, c)
					continue outer
				}
			}

			v2, ok := closing[c]
			if ok {
				n := len(s) - 1
				if s[n] != v2 {
					// fmt.Println(line)
					count += score[c]
					break
				}
				s = s[:n]
			} else {
				fmt.Println("Not working")
			}
		}
	}
	fmt.Println(count)
}
