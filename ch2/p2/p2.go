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

	x, y, aim := 0, 0, 0
	commands := strings.Split(string(data), "\n")
	for _, line := range commands {
		split := strings.Split(line, " ")
		direction := split[0]
		v, err := strconv.Atoi(split[1])
		check(err)

		switch direction {
		case "forward":
			x += v
			y += aim * v
		case "up":
			aim -= v
		case "down":
			aim += v
		}
	}
	fmt.Println(x * y)
}
