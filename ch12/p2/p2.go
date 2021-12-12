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

type Node struct {
	value    string
	children []*Node
}

func (node *Node) append(other_node *Node) {
	for _, onode := range node.children {
		if onode.value == other_node.value {
			return
		}
	}
	node.children = append(node.children, other_node)
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n")

	nodes := make(map[string]*Node, 0)
	for _, line := range lines {
		l := strings.Split(line, "-")
		node1, node2 := l[0], l[1]

		if _, ok := nodes[node1]; !ok {
			nodes[node1] = &Node{node1, make([]*Node, 0)}
		}
		if _, ok := nodes[node2]; !ok {
			nodes[node2] = &Node{node2, make([]*Node, 0)}
		}

		nodes[node1].append(nodes[node2])
		nodes[node2].append(nodes[node1])
	}

	type Data struct {
		path       []string
		lower_seen map[string]int
		upper_seen map[string]bool
	}
	s := make([]Data, 1)
	s[0] = Data{
		[]string{"start"},
		map[string]int{},
		map[string]bool{},
	}

	count := 0
	for len(s) > 0 {

		n := len(s) - 1
		data := s[n]

		path := data.path
		node := *nodes[path[len(path)-1]]

		// for _, node2 := range path {
		// 	fmt.Print(node2.value, ",")
		// }
		// fmt.Println()
		// fmt.Println(data.lower_seen)
		// fmt.Println(data.upper_seen)
		// fmt.Println()

		s = s[:n]

		if node.value == "end" {
			for _, node := range data.path {
				fmt.Print(node, ",")
			}
			fmt.Println()
			count++
			continue
		}

		for _, other_node := range node.children {
			if other_node.value == "start" {
				continue
			}

			lower_seen := make(map[string]int, 0)
			for key, value := range data.lower_seen {
				lower_seen[key] = value
			}
			upper_seen := make(map[string]bool, 0)
			for key, value := range data.upper_seen {
				upper_seen[key] = value
			}

			z := 1
			for _, seen := range lower_seen {
				if seen > 1 {
					z = 0
				}
			}

			if lower_seen[other_node.value] > z {
				continue
			}
			if upper_seen[other_node.value] {
				continue
			}

			if strings.ToUpper(other_node.value) == other_node.value {
				upper_seen[other_node.value] = true
			} else {
				lower_seen[other_node.value] += 1
				upper_seen = map[string]bool{}
			}

			sp := make([]string, len(path))
			copy(sp, path)
			sp = append(sp, other_node.value)

			new_data := Data{
				sp,
				lower_seen,
				upper_seen,
			}
			s = append(s, new_data)
		}
	}
	fmt.Println(count)
}
