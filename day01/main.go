package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {

	day := "01"
	test := 0

	dataPath := "../data/"
	var dataFile string
	if test == 0 {
		dataFile = dataPath + day + ".txt"
	} else if test == 1 {
		dataFile = dataPath + day + "_test.txt"
	} else {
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

	m := make(map[string]int)

	for _, l := range lines {
		m[l] += 1
	}

	result := 1
	for range 3 {
		max := 0
		max_k := ""
		for k, v := range m {
			if v > max {
				max = v
				max_k = k
			}
		}
		fmt.Println(max_k, max)
		v, _ := strconv.Atoi(max_k)
		result *= v
		delete(m, max_k)

	}

	return result
}

func solve2(lines []string) int {

	max_lines := len(lines)

	m := make(map[string]int)

	for _, l := range lines {
		m[l] += 1
	}

	result := 1
	for range 3 {
		min := max_lines
		min_k := ""
		for k, v := range m {
			if v < min {
				min = v
				min_k = k
			}
		}
		fmt.Println(min_k, min)
		v, _ := strconv.Atoi(min_k)
		result *= v
		delete(m, min_k)
	}

	return result
}
