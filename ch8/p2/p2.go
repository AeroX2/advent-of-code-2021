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

func compare(a []string, b []string) int {
	count := 0
	for _, c1 := range a {
		for _, c2 := range b {
			if c1 == c2 {
				count++
				break
			}
		}
	}
	return count
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	lines := strings.Split(string(data), "\n")

	final_count := 0
	for _, line := range lines {
		data := strings.Split(line, " | ")

		inputs := strings.Split(data[0], " ")
		mapping := make(map[int][]string, len(inputs))
		for i := len(inputs) - 1; i >= 0; i-- {
			input := strings.Split(inputs[i], "")
			// sort.Strings(input)

			switch len(input) {
			case 2:
				mapping[1] = input
			case 3:
				mapping[7] = input
			case 4:
				mapping[4] = input
			case 7:
				mapping[8] = input
			default:
				continue
			}
			inputs = append(inputs[:i], inputs[i+1:]...)
		}

		for len(inputs) > 0 {
			input := strings.Split(inputs[0], "")
			// sort.Strings(input)

			inputs = inputs[1:]

			if len(input) == 5 {
				// Number could be 2,3,5
				if compare(mapping[1], input) == 2 {
					mapping[3] = input
					continue
				}

				if compare(mapping[6], input) == 5 {
					mapping[5] = input
					continue
				}

				_, ok1 := mapping[3]
				_, ok2 := mapping[5]
				if ok1 && ok2 {
					mapping[2] = input
					continue
				}
			} else {
				// Number could be 0,6,9
				if compare(mapping[4], input) == 4 {
					mapping[9] = input
					continue
				}

				if compare(mapping[8], input) >= 6 && compare(mapping[1], input) == 2 {
					mapping[0] = input
					continue
				}

				_, ok1 := mapping[0]
				_, ok2 := mapping[9]
				if ok1 && ok2 {
					mapping[6] = input
					continue
				}
			}
			inputs = append(inputs, strings.Join(input, ""))
		}

		count := 0
		outputs := strings.Split(data[1], " ")
		for _, output := range outputs {
			for digit, key := range mapping {
				if len(key) == len(output) &&
					compare(key, strings.Split(output, "")) == len(key) {
					count *= 10
					count += digit
					break
				}
			}
		}
		fmt.Println(count)
		final_count += count
	}
	fmt.Println(final_count)
}
