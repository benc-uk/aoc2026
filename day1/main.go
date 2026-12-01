// Package day1 solves Advent of Code 2026 Day 1.
package main

import (
	"aoc2026/internal/input"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strconv"
)

func main() {
	ids := input.AsLinesArray("day1/input.txt")

	// Build map of occurances key'd by ID
	occurMap := make(map[int]int, len(ids))
	for _, id := range ids {
		idInt, err := strconv.Atoi(id)
		if err != nil {
			continue
		}

		occurMap[idInt]++
	}

	// Flat slice of all the unique keys
	keys := slices.Collect(maps.Keys(occurMap))

	// SliceStable doing ALL the work for us in this one! :)
	sort.SliceStable(keys, func(i, j int) bool {
		return occurMap[keys[i]] > occurMap[keys[j]]
	})

	// Answer 1 is first three, answer 2 is the last three
	fmt.Printf("🟢 Answer part 1: %d\n", keys[0]*keys[1]*keys[2])
	kl := len(keys)
	fmt.Printf("🟢 Answer part 2: %d\n", keys[kl-1]*keys[kl-2]*keys[kl-3])
}
