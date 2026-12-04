package main

import (
	"fmt"
	"strings"
	"time"

	"advent-2026/support"
)

func main() {
	input := support.ReadInput("input.txt")

	grid := make([][]string, 0)
	for _, row := range input {
		gridRow := make([]string, 0)
		for _, col := range strings.Split(row, "") {
			gridRow = append(gridRow, col)
		}
		grid = append(grid, gridRow)
	}

	var startTime time.Time
	var result int
	var executionTime int64
	startTime = time.Now()
	result = part1(grid)
	fmt.Printf("Part 1: %d\n", result)
	executionTime = time.Since(startTime).Milliseconds()
	fmt.Printf("Completed Part 1 in %d ms\n\n", executionTime)

	startTime = time.Now()
	result = part2(grid)
	fmt.Printf("Part 2: %d\n", result)
	executionTime = time.Since(startTime).Milliseconds()
	fmt.Printf("Completed Part 2 in %d ms\n\n", executionTime)
}

func part1(grid [][]string) int {
	squareCount := 0
	for r, row := range grid {
		for c, cell := range row {
			if cell == "#" {
				origin := support.Coord{Row: r, Col: c}
				downPairs := downPairs(grid, origin)
				rightPairs := rightPairs(grid, origin)
				squareCount += countBottomRightCorners(grid, origin, downPairs, rightPairs)
			}
		}
	}
	return squareCount
}

func part2(grid [][]string) int {
	squareCount := 0
	for r, row := range grid {
		for c, cell := range row {
			if cell == "#" {
				origin := support.Coord{Row: r, Col: c}
				possibleBottomLeftCorners := findBottomLeftCorners(origin, grid)
				for _, c1 := range possibleBottomLeftCorners {
					dist := distanceVector(origin, c1)
					if isTreePresent(origin, support.Coord{Row: dist.Col * -1, Col: dist.Row}, grid) {
						if isTreePresent(c1, support.Coord{Row: dist.Col * -1, Col: dist.Row}, grid) {
							squareCount++
						}
					}
				}
			}
		}
	}

	return squareCount
}

func downPairs(grid [][]string, corner support.Coord) []int {
	pairs := make([]int, 0)
	for r := corner.Row + 1; r < len(grid); r++ {
		if grid[r][corner.Col] == "#" {
			pairs = append(pairs, r)
		}
	}
	return pairs
}

func rightPairs(grid [][]string, corner support.Coord) []int {
	pairs := make([]int, 0)
	for c := corner.Col + 1; c < len(grid); c++ {
		if grid[corner.Row][c] == "#" {
			pairs = append(pairs, c)
		}
	}
	return pairs
}

func countBottomRightCorners(grid [][]string, origin support.Coord, downPairs []int, rightPairs []int) int {
	count := 0
	for _, r := range downPairs {
		for _, c := range rightPairs {
			if grid[r][c] == "#" && (r-origin.Row == c-origin.Col) {
				count++
			}
		}
	}
	return count
}

func distanceVector(origin, target support.Coord) support.Coord {
	dR := target.Row - origin.Row
	dC := target.Col - origin.Col
	return support.Coord{Row: dR, Col: dC}
}

func isTreePresent(origin, distance support.Coord, grid [][]string) bool {
	newRow := origin.Row + distance.Row
	if newRow < 0 || newRow >= len(grid) {
		return false
	}
	newCol := origin.Col + distance.Col
	if newCol < 0 || newCol >= len(grid) {
		return false
	}
	return (grid[newRow][newCol] == "#")
}

func findBottomLeftCorners(origin support.Coord, grid [][]string) []support.Coord {
	corners := make([]support.Coord, 0)
	for r := origin.Row + 1; r < len(grid); r++ {
		for c := 0; c <= origin.Col; c++ {
			if grid[r][c] == "#" {
				corners = append(corners, support.Coord{Row: r, Col: c})
			}
		}
	}
	return corners
}
