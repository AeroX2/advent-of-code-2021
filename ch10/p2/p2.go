package main

import (
	"fmt"
	"os"
	"sort"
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

	scores := make([]int, 0)

	score := make(map[rune]int, 0)
	score['('] = 1
	score['['] = 2
	score['{'] = 3
	score['<'] = 4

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
					s = nil
					break
				}
				s = s[:n]
			}
		}

		total_score := 0
		for i := range s {
			v := s[len(s)-1-i]
			total_score *= 5
			total_score += score[v]
		}
		if total_score > 0 {
			scores = append(scores, total_score)
		}
	}

	sort.Ints(scores)
	fmt.Println(scores[len(scores)/2])
}
