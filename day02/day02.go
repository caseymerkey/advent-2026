package main

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
	"time"

	"advent-2026/support"
)

func main() {
	input := support.ReadInput("input.txt")
	// input := []string{"vbgyor"}

	instructions := strings.Split(input[0], "")

	var startTime time.Time
	var result int
	var executionTime int64
	startTime = time.Now()
	result = part1(instructions)
	fmt.Printf("Part 1: %d\n", result)
	executionTime = time.Since(startTime).Milliseconds()
	fmt.Printf("Completed Part 1 in %d ms\n\n", executionTime)

	startTime = time.Now()
	result = part2(instructions)
	fmt.Printf("Part 2: %d\n", result)
	executionTime = time.Since(startTime).Milliseconds()
	fmt.Printf("Completed Part 2 in %d ms\n\n", executionTime)
}

func part1(instructions []string) int {
	colorMap := make(map[string]int)
	for k, v := range "roygbv" {
		colorMap[string(v)] = k
	}

	distance := 0
	previousWaypoint := "r"
	for _, waypoint := range instructions {
		d := colorMap[waypoint] - colorMap[previousWaypoint]
		if d > 0 {
			distance += d
		} else if d == 0 {
			distance += 6
		} else {
			distance += (6 + colorMap[waypoint]) - colorMap[previousWaypoint]
		}
		previousWaypoint = waypoint
	}

	return distance
}

type N struct {
	x int
}

func part2(input []string) int {

	weights := make(map[string]int)
	for k, v := range "rvbgyo" {
		weights[string(v)] = k
	}
	slices.SortFunc(input, func(a, b string) int {
		val := cmp.Compare(weights[a], weights[b])
		return val
	})
	return part1(input)
}
