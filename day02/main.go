package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {

	day := "02"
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

	program := "r" + lines[0]

	waypoints := "roygbvroygbv"
	distances := make(map[string]int)
	distance := 0
	for i, s1 := range waypoints[:6] {
		for j, s2 := range waypoints[i : i+7] {
			if j == 0 {
				distance = 6
			} else {
				distance = j
			}
			distances[string(s1)+string(s2)] = distance
		}
	}

	for i := range program[:len(program)-1] {
		result += distances[program[i:i+2]]
	}

	return result
}

func solve2(lines []string) int {
	result := 0

	program := lines[0]
	num_colors := make(map[string]int)
	steps_remaining := 0

	for _, s := range program {
		num_colors[string(s)] += 1
		steps_remaining += 1
	}

	waypoints := "roygbvroygbv"
	distances := make(map[string]map[string]int)
	distance := 0
	for i, s1 := range waypoints[:6] {
		for j, s2 := range waypoints[i : i+7] {
			if j == 0 {
				distance = 6
			} else {
				distance = j
			}
			if distances[string(s1)] == nil {
				distances[string(s1)] = make(map[string]int)
			}
			distances[string(s1)][string(s2)] = distance
		}
	}

	farthest_map := get_farthest(num_colors, distances)
	act_color := "r"
	last_color := ""

	for {
		last_color = act_color
		act_color = farthest_map[last_color]
		dist := distances[last_color][act_color]
		result += dist
		num_colors[act_color] -= 1
		if num_colors[act_color] == 0 {
			farthest_map = get_farthest(num_colors, distances)
		}
		steps_remaining -= 1

		if steps_remaining == 0 {
			break
		}
	}
	return result
}

func get_farthest(num_colors map[string]int, distances map[string]map[string]int) map[string]string {

	farthest_map := make(map[string]string)

	for s1, map2 := range distances {
		farthest := ""
		farthest_dist := 0
		for s2, dist := range map2 {
			if dist > farthest_dist && num_colors[s2] > 0 {
				farthest_dist = dist
				farthest = s2
			}
		}
		farthest_map[s1] = farthest
	}

	return farthest_map

}
