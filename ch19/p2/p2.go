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

type Coord struct {
	x int
	y int
	z int
}
type Beacon Coord
type Scanner struct {
	index   int
	beacons []Beacon
}

func (scanner Scanner) apply_rotation(rotation Matrix) Scanner {
	beacons := make([]Beacon, len(scanner.beacons))
	copy(beacons, scanner.beacons)

	for i, beacon := range beacons {
		beacons[i].x = beacon.x*rotation[0][0] + beacon.y*rotation[0][1] + beacon.z*rotation[0][2]
		beacons[i].y = beacon.x*rotation[1][0] + beacon.y*rotation[1][1] + beacon.z*rotation[1][2]
		beacons[i].z = beacon.x*rotation[2][0] + beacon.y*rotation[2][1] + beacon.z*rotation[2][2]
	}
	return Scanner{scanner.index, beacons}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func (scanner Scanner) apply_translation(translation Coord) *Scanner {
	beacons := make([]Beacon, len(scanner.beacons))
	copy(beacons, scanner.beacons)

	for i := range beacons {
		beacons[i].x += translation.x
		beacons[i].y += translation.y
		beacons[i].z += translation.z
	}
	return &Scanner{scanner.index, beacons}
}

func (scanner Scanner) compare(cache *map[Beacon]bool) bool {
	v := *cache
	count := 0
	for _, beacon := range scanner.beacons {
		if _, ok := v[beacon]; ok { // &&
			count++
			if count >= 6 {
				return true
			}
		}
	}
	return false
}

func (scanner Scanner) check(other_scanner Scanner, cache *map[Beacon]bool) (*Scanner, *Beacon) {
	for _, beacon := range scanner.beacons {
		for _, other_beacon := range other_scanner.beacons {
			translation := Coord{beacon.x - other_beacon.x, beacon.y - other_beacon.y, beacon.z - other_beacon.z}
			translated_scanner := other_scanner.apply_translation(translation)
			if translated_scanner.compare(cache) {
				return translated_scanner, &Beacon{translation.x, translation.y, translation.z}
			}
		}
	}
	return nil, nil
}

func main() {
	data, err := os.ReadFile("../input1.txt")
	check(err)

	scanners_data := strings.Split(string(data), "\n\n")
	scanners := make([]Scanner, len(scanners_data))
	for i, scanner_data := range scanners_data {
		beacons := make([]Beacon, 0)
		for _, beacon := range strings.Split(scanner_data, "\n")[1:] {
			d := sna_to_na(strings.Split(beacon, ","))
			beacons = append(beacons, Beacon{d[0], d[1], d[2]})
		}
		scanners[i] = Scanner{i, beacons}
	}

	rotations := generate_all_rotations()

	full_scanner := scanners[0]
	scanner_coords := make([]Beacon, 0)

	cache := make(map[Beacon]bool, 0)
	for _, beacon := range full_scanner.beacons {
		cache[beacon] = true
	}

	scanners = scanners[1:]
	for len(scanners) > 0 {
		scanner_found := -1
	outer:
		for i, other_scanner := range scanners {
			for _, rotation := range rotations {
				other_scanner_rotated := other_scanner.apply_rotation(rotation)
				other_scanner_translated, tb := full_scanner.check(other_scanner_rotated, &cache)

				if other_scanner_translated != nil {
					scanner_found = i
					scanner_coords = append(scanner_coords, *tb)

					for _, beacon := range other_scanner_translated.beacons {
						if _, ok := cache[beacon]; !ok {
							cache[beacon] = true
							full_scanner.beacons = append(full_scanner.beacons, beacon)
						}
					}
					break outer
				}
			}
		}
		if scanner_found != -1 {
			scanners = append(scanners[:scanner_found], scanners[scanner_found+1:]...)
		}
	}

	max_distance := 0
	for _, scanner := range scanner_coords {
		for _, scanner2 := range scanner_coords {
			v := abs(scanner.x-scanner2.x) + abs(scanner.y-scanner2.y) + abs(scanner.z-scanner2.z)
			if v > max_distance {
				max_distance = v
			}
		}
	}
	fmt.Println(max_distance)
}
