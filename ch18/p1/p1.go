package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

type Pair struct {
	parent_pair *Pair

	left_pair   *Pair
	left_value  int
	right_pair  *Pair
	right_value int
}

func (pair Pair) add(other_pair Pair) Pair {
	return Pair{
		nil,
		&pair,
		-1,
		&other_pair,
		-1,
	}
}

func find_helper(pair *Pair, depth int) (*Pair, int) {
	if depth == 4 {
		return pair, 0
	}

	if pair.left_value > 9 || pair.right_value > 9 {
		return pair, 1
	}

	if pair.left_pair != nil {
		p, r := find_helper(pair.left_pair, depth+1)
		if r != -1 {
			return p, r
		}
	}

	if pair.right_pair != nil {
		p, r := find_helper(pair.right_pair, depth+1)
		if r != -1 {
			return p, r
		}
	}
	return nil, -1
}

func (pair *Pair) find() (*Pair, int) {
	p, r := find_helper(pair, 0)
	for p.parent_pair != nil {
		p = p.parent_pair
	}
	return p, r
}

func explode_helper(pair *Pair, explode int, order bool) bool {
	if pair.left_value != -1 {
		pair.left_value += explode
		return true
	}

	if pair.right_value != -1 {
		pair.right_value += explode
		return true
	}

	if pair.parent_pair == nil {
		return true
	}

	p := pair.parent_pair
	if order {
		if explode_helper(p.left_pair, explode, order) ||
			explode_helper(p.right_pair, explode, order) {
			return true
		}
	} else {
		if explode_helper(p.right_pair, explode, order) ||
			explode_helper(p.left_pair, explode, order) {
			return true
		}
	}
	return false
}

func (pair *Pair) explode() *Pair {
	if pair.parent_pair.left_pair != nil {
		explode_helper(pair.parent_pair, pair.right_value, false)
		pair.parent_pair.left_pair = nil
	} else if pair.parent_pair.right_pair != nil {
		explode_helper(pair.parent_pair, pair.left_value, true)
		pair.parent_pair.right_pair = nil
	}

	return pair
}

func (pair *Pair) split() {
}

func print_helper(pair Pair) string {
	if pair.left_value != -1 && pair.right_value != -1 {
		return "[" + strconv.Itoa(pair.left_value) + "," + strconv.Itoa(pair.right_value) + "]"
	}

	ls := ""
	if pair.left_pair != nil {
		ls = print_helper(*pair.left_pair)
	} else {
		ls = strconv.Itoa(pair.left_value)
	}

	rs := ""
	if pair.right_pair != nil {
		rs = print_helper(*pair.right_pair)
	} else {
		rs = strconv.Itoa(pair.right_value)
	}

	return "[" + ls + "," + rs + "]"
}

func (pair Pair) print() string {
	return print_helper(pair)
}

func (pair Pair) magnitude() int {
	return 0
}

func parse(line string) Pair {
	s := make([]interface{}, 0)

	for _, c := range line {
		n := len(s) - 1
		if c == '[' || c == ',' || unicode.IsDigit(c) {
			s = append(s, string(c))
		} else if c == ']' {
			l := s[n-2]
			r := s[n]

			var left_pair *Pair
			var right_pair *Pair
			left_value := -1
			right_value := -1

			if v, ok := l.(string); ok {
				q, err := strconv.Atoi(v)
				check(err)
				left_value = q
			} else {
				q, _ := l.(Pair)
				left_pair = &q
			}

			if v, ok := r.(string); ok {
				q, err := strconv.Atoi(v)
				check(err)
				right_value = q
			} else {
				q, _ := r.(Pair)
				right_pair = &q
			}

			np := Pair{
				nil,
				left_pair,
				left_value,
				right_pair,
				right_value,
			}
			if left_pair != nil {
				left_pair.parent_pair = &np
			}
			if right_pair != nil {
				right_pair.parent_pair = &np
			}

			s = s[:n-3]
			s = append(s, np)
		}
	}
	return s[0].(Pair)
}

func main() {
	data, err := os.ReadFile("../example2.txt")
	check(err)

	pairs := make([]Pair, 0)
	for _, line := range strings.Split(string(data), "\n") {
		pairs = append(pairs, parse(line))
	}

	for _, pair := range pairs {
		p, r := pair.find()
		if r == 0 {
			// p = p.explode()
		} else if r == 1 {
			p.split()
		}

		fmt.Println(p.print())
	}
}
