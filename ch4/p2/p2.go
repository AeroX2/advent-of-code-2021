package main

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func string_to_numbers(s string, seperator string) []int {
	re := regexp.MustCompile(seperator)
	split := re.Split(strings.TrimSpace(s), -1)
	numbers := make([]int, len(split))
	for i, s := range split {
		v, err := strconv.Atoi(s)
		check(err)
		numbers[i] = v
	}
	return numbers
}

type Cell struct {
	value  int
	marked bool
}

type Board [][]Cell

func (board *Board) find(number int) {
	for i, line := range *board {
		for ii, cell := range line {
			if cell.value == number {
				(*board)[i][ii].marked = true
			}
		}
	}
}

func (board *Board) check() bool {
	board_ := *board
	for _, line := range board_ {
		for _, cell := range line {
			if !cell.marked {
				goto invalid
			}
		}
		return true
	invalid:
	}

	for x := 0; x < len(board_[0]); x++ {
		for y := 0; y < len(board_); y++ {
			if !board_[y][x].marked {
				goto invalid2
			}
		}
		return true
	invalid2:
	}

	return false
}

func (board Board) sum() int {
	sum := 0
	for _, line := range board {
		for _, cell := range line {
			if !cell.marked {
				sum += cell.value
			}
		}
	}
	return sum
}

func (board Board) print() {
	for _, line := range board {
		for _, cell := range line {
			fmt.Printf("%d ", cell.value)
		}
		fmt.Println()
	}
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)
	lines := strings.Split(string(data), "\n")
	numbers := string_to_numbers(lines[0], ",")
	fmt.Println(numbers)

	boards := make([]Board, 0)
	current_board := make(Board, 0)
	for _, line := range lines[2:] {
		if line == "" {
			boards = append(boards, current_board)
			current_board = nil
		} else {
			n := string_to_numbers(line, " +")
			cells := make([]Cell, len(n))
			for i, v := range n {
				cells[i] = Cell{value: v, marked: false}
			}
			current_board = append(current_board, cells)
		}
	}

	var board Board
	var number int
outer:
	for _, number = range numbers {
		for i := len(boards) - 1; i >= 0; i-- {
			board = boards[i]

			board.find(number)
			if board.check() {
				board.print()

				if len(boards) == 1 {
					break outer
				}
				// boards[i] = boards[len(boards)-1]
				// boards = boards[:len(boards)-1]
				boards = append(boards[:i], boards[i+1:]...)
			}
		}
	}
	fmt.Println(number * board.sum())
}
