package main

import (
	"fmt"
	"math"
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

func find_helper(node *Node, depth int) (*Node, int) {
	if depth == 4 {
		return node, 0
	}

	if node.left.value > 9 || node.right.value > 9 {
		return node, 1
	}

	if node.left.point != nil {
		p, r := find_helper(node.left.point, depth+1)
		if r != -1 {
			return p, r
		}
	}

	if node.right.point != nil {
		p, r := find_helper(node.right.point, depth+1)
		if r != -1 {
			return p, r
		}
	}
	return nil, -1
}

func (node *Node) find() (*Node, int) {
	p, r := find_helper(node, 0)
	return p, r
}

func (node *Node) explode() *Node {

	return nil
}

func (node *Node) split() Node {
	if node.left.value > 9 {
		q := float64(node.left.value) / 2
		a := int(math.Ceil(q))
		b := int(math.Floor(q))

		node.left.value = -1
		node.left.point = &Node{
			node,
			NodeV{a, nil},
			NodeV{b, nil},
		}
	}
	if node.right.value > 9 {
		q := float64(node.right.value) / 2
		a := int(math.Ceil(q))
		b := int(math.Floor(q))

		node.right.value = -1
		node.right.point = &Node{
			node,
			NodeV{a, nil},
			NodeV{b, nil},
		}
	}

	if node.left.point != nil {
		node.left.point.split()
	}
	if node.right.point != nil {
		node.right.point.split()
	}
	return *node
}

func (node Node) parent_() Node {
	for node.parent != nil {
		node = *node.parent
	}
	return node
}

func print_helper(node Node) string {
	if node.left.value != -1 && node.right.value != -1 {
		return "[" + strconv.Itoa(node.left.value) + "," + strconv.Itoa(node.right.value) + "]"
	}

	ls := ""
	if node.left.point != nil {
		ls = print_helper(*node.left.point)
	} else {
		ls = strconv.Itoa(node.left.value)
	}

	rs := ""
	if node.right.point != nil {
		rs = print_helper(*node.right.point)
	} else {
		rs = strconv.Itoa(node.right.value)
	}

	return "[" + ls + "," + rs + "]"
}

func (node Node) print() {
	fmt.Println(print_helper(node.parent_()))
}

func (node Node) magnitude() int {
	return 0
}

type NodeV struct {
	value int
	point *Node
}

type Node struct {
	parent *Node
	left   NodeV
	right  NodeV
}

func parse(line string) Node {

	s := make([]bool, 1)
	s[0] = true

	var last_parent *Node
	var parent *Node
	for _, c := range line {
		n := len(s) - 1
		if c == '[' {
			new_node := Node{parent, NodeV{-1, nil}, NodeV{-1, nil}}
			if parent != nil {
				if s[n] {
					parent.left.point = &new_node
				} else {
					parent.right.point = &new_node
				}
			}
			parent = &new_node
			s = append(s, true)
		} else if c == ',' {
			s[n] = false
		} else if unicode.IsDigit(c) {
			if s[n] {
				parent.left.value = int(c - '0')
			} else {
				parent.right.value = int(c - '0')
			}
		} else if c == ']' {
			s = s[:n]
			last_parent = parent
			parent = parent.parent
		}
	}
	return *last_parent
}

func main() {
	data, err := os.ReadFile("../example2.txt")
	check(err)

	pairs := make([]Node, 0)
	for _, line := range strings.Split(string(data), "\n") {
		pairs = append(pairs, parse(line))
	}

	pairs[0].left.value += 5

	for _, p := range pairs {
		mtype := 0
		var node *Node
		for mtype != -1 {
			node, mtype = p.find()
			if mtype == 0 {
				fmt.Println("explode")
				p = *node.explode()
				p.print()
			} else if mtype == 1 {
				fmt.Println("split")
				p = node.split()
				p.print()
			}
		}
	}
}
