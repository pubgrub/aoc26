package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	day := "03"
	test := 0

	dataPath := "../data/"
	var dataFile string
	switch test {
	case 0:
		dataFile = dataPath + day + ".txt"
	case 1:
		dataFile = dataPath + day + "_test.txt"
	default:
		dataFile = fmt.Sprintf("%s%d%s", dataPath+day+"_test_", test, ".txt")
	}

	fmt.Println("Advent of Code, Day " + day)
	fmt.Println("Puzzle data: " + dataFile)

	data, err := os.ReadFile(dataFile)
	if err != nil {
		panic(err)
	}

	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	fmt.Println("Part 1: ", solve1(lines))
	fmt.Println("Part 2: ", solve2(lines))

}

func solve1(lines []string) int {
	result := 0

	for y1, l := range lines[:len(lines)-1] {
		for x1, s1 := range l[:len(l)-1] {
			if string(s1) != "#" {
				continue
			}
			for dx, s2 := range l[x1+1:] {
				if string(s2) != "#" {
					continue
				}
				x2 := x1 + dx + 1
				y2 := y1 + dx + 1
				if y2 < len(lines) {
					if string(lines[y2][x1]) == "#" &&
						string(lines[y2][x2]) == "#" {
						result += 1
					}
				}
			}
		}
	}

	return result
}

func solve2(lines []string) int {
	result := 0

	for y1, l := range lines[:len(lines)-1] {
		// find first match
		for x1, s1 := range l[:len(l)-1] {
			if string(s1) != "#" {
				continue
			}
			// find second match
			for dy2, l2 := range lines[y1 : len(lines)-1] {
				range_start := x1 + 1
				range_end := min(len(lines)-y1-dy2+x1, len(lines))
				if range_end < range_start {
					continue
				}
				for dx2, s2 := range l2[range_start:range_end] {
					if string(s2) != "#" {
						continue
					}
					x2 := x1 + dx2 + 1
					y2 := y1 + dy2

					x3 := x2 - dy2
					y3 := y2 + dx2 + 1
					if x3 < 0 ||
						y3 >= len(lines) ||
						string(lines[y3][x3]) != "#" {
						continue
					}

					x4 := x1 - dy2
					y4 := y1 + dx2 + 1
					if x4 < 0 ||
						y4 >= len(lines) ||
						string(lines[y4][x4]) != "#" {
						continue
					}
					result += 1
				}
			}
		}
	}

	return result
}
