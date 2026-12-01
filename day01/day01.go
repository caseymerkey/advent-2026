package main

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"advent-2026/support"
)

func main() {
	input := support.ReadInput("input.txt")

	var startTime time.Time
	var result int
	var executionTime int64
	startTime = time.Now()
	result = part1(input)
	fmt.Printf("Part 1: %d\n", result)
	executionTime = time.Since(startTime).Milliseconds()
	fmt.Printf("Completed Part 1 in %d ms\n\n", executionTime)

	startTime = time.Now()
	result = part2(input)
	fmt.Printf("Part 2: %d\n", result)
	executionTime = time.Since(startTime).Milliseconds()
	fmt.Printf("Completed Part 2 in %d ms\n\n", executionTime)
}

func part1(input []string) int {

	counts := make(map[int]int)
	for _, line := range input {
		n, _ := strconv.Atoi(line)
		counts[n] = counts[n] + 1
	}

	var count1, count2, count3 int
	var val1, val2, val3 int
	for val, count := range counts {
		if count > count1 {
			count3 = count2
			val3 = val2
			count2 = count1
			val2 = val1
			count1 = count
			val1 = val
		} else if count > count2 {
			count3 = count2
			val3 = val2
			count2 = count
			val2 = val
		} else if count > count3 {
			count3 = count
			val3 = val
		}
	}

	return val1 * val2 * val3
}

func part2(input []string) int {

	counts := make(map[int]int)
	for _, line := range input {
		n, _ := strconv.Atoi(line)
		counts[n] = counts[n] + 1
	}

	count1, count2, count3 := math.MaxInt, math.MaxInt, math.MaxInt
	var val1, val2, val3 int
	for val, count := range counts {
		if count < count1 {
			count3 = count2
			val3 = val2
			count2 = count1
			val2 = val1
			count1 = count
			val1 = val
		} else if count < count2 {
			count3 = count2
			val3 = val2
			count2 = count
			val2 = val
		} else if count < count3 {
			count3 = count
			val3 = val
		}
	}

	return val1 * val2 * val3
}
