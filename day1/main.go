// Package day1 solves Advent of Code 2026 Day 1.
package main

import (
	"fmt"
	"maps"
	"os"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func main() {
	// Read the file into a string array
	cwd, _ := os.Getwd()
	bytes, err := os.ReadFile(path.Join(cwd, "day1/input.txt"))
	if err != nil {
		panic("💥 bugger: can't read input.txt")
	}
	input := string(bytes)
	ids := strings.Split(input, "\n")
	fmt.Printf("Input contains: %d IDs\n", len(ids))

	// Holds ID -> occurance count map
	occurMap := make(map[string]int, len(ids))

	// Build map of occurances key'd by ID
	for _, id := range ids {
		if id != "" {
			occurMap[id]++
		}
	}

	// Flat slice of all the unique keys
	keys := slices.Collect(maps.Keys(occurMap))

	// SliceStable doing ALL the work for us in this one! :)
	sort.SliceStable(keys, func(i, j int) bool {
		return occurMap[keys[i]] > occurMap[keys[j]]
	})

	// Answer 1 is top 3, most frequent IDs multiplied togther
	fmt.Println("\n🟢 Answer part 1:")
	answerMost := 1
	for i := range 3 {
		fmt.Printf("%s => %d\n", keys[i], occurMap[keys[i]])
		idint, _ := strconv.Atoi(keys[i])
		answerMost = answerMost * idint
	}
	fmt.Printf("Most freq #3 answer: %d\n", answerMost)

	// Answer 2 is bottom 3, least frequent IDs multiplied togther
	sort.SliceStable(keys, func(i, j int) bool {
		return occurMap[keys[i]] < occurMap[keys[j]]
	})

	fmt.Println("\n🟢 Answer part 2:")
	answerLeast := 1
	for i := range 3 {
		fmt.Printf("%s => %d\n", keys[i], occurMap[keys[i]])
		idint, _ := strconv.Atoi(keys[i])
		answerLeast = answerLeast * idint
	}
	fmt.Printf("Least freq #3 answer: %d\n", answerLeast)
}
