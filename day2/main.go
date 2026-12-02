// Package day2 solves Advent of Code 2026 Day 2
package main

import (
	"aoc2026/internal/input"
	"fmt"
	"strings"
)

var lookup = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func main() {
	input := input.AsString("day2/input.txt")

	fmt.Printf("🟢 Answer part 1: %d\n", calcDist(input))

	newProg := maximizeProg(input)
	fmt.Printf("🟢 Answer part 2: %d\n", calcDist(newProg))
}

func calcDist(input string) int {
	pos := 0

	for _, i := range input {
		move := lookup[string(i)] - pos%6
		if move <= 0 {
			move += 6
		}

		pos += move
	}

	return pos
}

func maximizeProg(input string) string {
	c := []int{0, 0, 0, 0, 0, 0}

	for _, i := range input {
		c[lookup[string(i)]]++
	}

	return strings.Repeat("r", c[0]) + strings.Repeat("v", c[5]) + strings.Repeat("b", c[4]) + strings.Repeat("g", c[3]) + strings.Repeat("y", c[2]) + strings.Repeat("o", c[1])
}
