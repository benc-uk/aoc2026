// Package input is a helper for reading files, it's staggeringly basic
package input

import (
	"fmt"
	"os"
	"strings"
)

// AsString reads a file into big ol' string
func AsString(path string) string {
	bytes, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("💩 file loading error: %v", err)
		os.Exit(1)
	}

	return string(bytes)
}

// AsLinesArray reads a file into array of strings, one line per entry
func AsLinesArray(path string) []string {
	return strings.Split(AsString(path), "\n")
}
