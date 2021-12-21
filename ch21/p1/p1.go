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

	s := strings.Split(string(data), "\n")
	s1, s2 := s[0], s[1]
	p1, err := strconv.Atoi(s1[strings.LastIndex(s1, " ")+1:])
	check(err)
	p2, err := strconv.Atoi(s2[strings.LastIndex(s2, " ")+1:])
	check(err)

	p1_score, p2_score := 0, 0
	for step := 0; true; step++ {
		if step%2 == 0 {
			p1 += (1 + step*3) + (2 + step*3) + (3 + step*3)
			p1 = (p1-1)%10 + 1
			p1_score += p1
			// fmt.Println(p1_score)
		} else {
			p2 += (1 + step*3) + (2 + step*3) + (3 + step*3)
			p2 = (p2-1)%10 + 1
			p2_score += p2
			// fmt.Println(p2_score)
		}

		if p1_score >= 1000 {
			fmt.Println("Player 1 wins!")
			fmt.Println(p2_score * (step + 1) * 3)
			break
		} else if p2_score >= 1000 {
			fmt.Println("Player 2 wins!")
			fmt.Println(p1_score * (step + 1) * 3)
			break
		}
	}
}
