// Package day1 solves Advent of Code 2026 Day 1.
package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Read the file into a string array
	bytes, _ := os.ReadFile("day1/input.txt")
	ids := strings.Split(string(bytes), "\n")

	// Build map of occurances key'd by ID
	occurMap := make(map[int]int, len(ids))
	for _, id := range ids {
		if id != "" {
			idInt, _ := strconv.Atoi(id)
			occurMap[idInt]++
		}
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
