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
	for _, line := range lines {
		outputs := strings.Split(line, " | ")[1]
		for _, digit := range strings.Split(outputs, " ") {
			switch len(digit) {
			case 2:
				count++
			case 4:
				count++
			case 3:
				count++
			case 7:
				count++
			}
		}
	}
	fmt.Println(count)
}
