package main

import (
	"container/heap"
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

type Item struct {
	value    Coord // The value of the item; arbitrary.
	priority int   // The priority of the item in the queue.
	// The index is needed by update and is maintained by the heap.Interface methods.
	index int // The index of the item in the heap.
}

// A PriorityQueue implements heap.Interface and holds Items.
type PriorityQueue []*Item

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	// We want Pop to give us the highest, not lowest, priority so we use greater than here.
	return pq[i].priority < pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x interface{}) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() interface{} {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil  // avoid memory leak
	item.index = -1 // for safety
	*pq = old[0 : n-1]
	return item
}

func sna_to_na(s []string) []int {
	r := make([]int, len(s))
	for i, n := range s {
		v, err := strconv.Atoi(n)
		check(err)
		r[i] = v
	}
	return r
}

type Grid [][]int

type Coord struct {
	x int
	y int
}

func (grid Grid) at(c Coord) int {
	x, y := c.x, c.y

	if y < 0 || y > len(grid)*5-1 {
		return -1
	}
	if x < 0 || x > len(grid[0])*5-1 {
		return -1
	}

	scalar := x/len(grid[0]) + y/len(grid)
	v := grid[y%len(grid)][x%len(grid[0])] + scalar
	if v > 9 {
		return v % 9
	}
	return v
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n")

	grid := make(Grid, len(lines))
	for i, line := range lines {
		grid[i] = sna_to_na(strings.Split(line, ""))
	}
	max_x, max_y := len(grid[0])*5-1, len(grid)*5-1

	for y := 0; y < max_y+1; y++ {
		for x := 0; x < max_x+1; x++ {
			fmt.Print(grid.at(Coord{x, y}))
		}
		fmt.Println()
	}

	frontier := make(PriorityQueue, 1)
	came_from := make(map[Coord]*Coord, 0)
	cost_so_far := make(map[Coord]int, 0)

	start := Coord{0, 0}
	frontier[0] = &Item{
		start, 0, 0,
	}
	heap.Init(&frontier)

	came_from[start] = nil
	cost_so_far[start] = 0

	directions := []Coord{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for len(frontier) > 0 {
		item := heap.Pop(&frontier).(*Item)
		c := item.value

		if c.x == max_x && c.y == max_y {
			cost := 0
			for c.x != 0 || c.y != 0 {
				cost += grid.at(c)
				c = *came_from[c]
				fmt.Println(c)
			}
			fmt.Println(cost)
			break
		}

		for _, direction := range directions {
			new_coord := (Coord{c.x + direction.x, c.y + direction.y})
			v := grid.at(new_coord)
			if v == -1 {
				continue
			}

			new_cost := cost_so_far[c] + v
			if cost, ok := cost_so_far[new_coord]; !ok || new_cost < cost {
				cost_so_far[new_coord] = new_cost
				priority := new_cost + (abs(new_coord.x-max_x) + abs(new_coord.y-max_y))

				came_from[new_coord] = &c
				frontier.Push(&Item{
					new_coord,
					priority,
					0,
				})
			}
		}
	}
}
