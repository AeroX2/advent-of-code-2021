package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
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

type Matrix [][]int

func rotation_matrix(x float64, y float64, z float64) Matrix {
	ca := int(math.Cos(x))
	sa := int(math.Sin(x))

	cb := int(math.Cos(y))
	sb := int(math.Sin(y))

	cy := int(math.Cos(z))
	sy := int(math.Sin(z))

	return Matrix{
		{ca * cb, ca*sb*sy - sa*cy, ca*sb*cy + sa*sy},
		{sa * cb, sa*sb*sy + ca*cy, sa*sb*cy - ca*sy},
		{-sb, cb * sy, cb * cy},
	}
}

func generate_all_rotations() []Matrix {
	rotations := make([]Matrix, 0)

	r := [4]float64{0, math.Pi / 2, math.Pi, -math.Pi / 2}
	for _, v := range r {
		rotations = append(rotations, rotation_matrix(v, 0, 0))

		rotations = append(rotations, rotation_matrix(v, math.Pi, 0))
		rotations = append(rotations, rotation_matrix(v, math.Pi/2, 0))
		rotations = append(rotations, rotation_matrix(v, -math.Pi/2, 0))

		rotations = append(rotations, rotation_matrix(v, 0, math.Pi/2))
		rotations = append(rotations, rotation_matrix(v, 0, -math.Pi/2))
	}

	return rotations
}

type Beacon struct {
	x int
	y int
	z int
}

type Scanner struct {
	beacons []Beacon
}

func main() {
	data, err := os.ReadFile("../example1.txt")
	check(err)

	scanners_data := strings.Split(string(data), "\n\n")
	scanners := make([]Scanner, len(scanners_data))
	for i, scanner_data := range scanners_data {
		beacons := make([]Beacon, 0)
		for _, beacon := range strings.Split(scanner_data, "\n")[1:] {
			d := sna_to_na(strings.Split(beacon, ","))
			beacons = append(beacons, Beacon{d[0], d[1], d[2]})
		}
		scanners[i] = Scanner{beacons}
	}

	fmt.Println(scanners)
	rotations := generate_all_rotations()

	func check() {
		for _,beacon := range scanner.beacons {
			for _,other_beacon := range other_scanner.beacons {
				translated_beacons = other_scanner.apply_translation(beacon.minus(other_beacon))
				if (scanner.compare(translated_beacons) >= 12) {
					return true
				}
			}
		}
		return false
	}

	// scanner_map
	for len(scanners) > 0 {
		scanner := scanners[0]
		scanner_found := -1
	outer:
		for i, other_scanner := range scanners[1:] {
			for _, rotation := range rotations {
				other_scanner = other_scanner.apply_rotation(rotation)
				if scanner.check(other_scanner) {
					scanner_found = i
					break outer
				}
			}
		}
		scanners = append(scanners[:scanner_found], scanners[scanner_found+1:]...)
	}
}
