package utils

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"golang.org/x/term"
)

func GetLines(input string) []string {
	return strings.Split(strings.ReplaceAll(input, "\r\n", "\n"), "\n")
}

// colorsEnabled - Only emit ANSI color codes when writing to a terminal and NO_COLOR (https://no-color.org) isn't set
var colorsEnabled = term.IsTerminal(int(os.Stdout.Fd())) && os.Getenv("NO_COLOR") == ""

var ansiColors = map[string]string{
	"red":     "\033[31m",
	"green":   "\033[32m",
	"yellow":  "\033[33m",
	"blue":    "\033[34m",
	"magenta": "\033[35m",
	"cyan":    "\033[36m",
	"white":   "\033[97m",
	"gray":    "\033[90m",
}

// ColorText - Wrap text in an ANSI color (see ansiColors). Unknown colors, or output that isn't a terminal, get plain text.
func ColorText[V any](color string, text V) string {
	asString := fmt.Sprintf("%v", text)
	code, ok := ansiColors[color]
	if !colorsEnabled || !ok {
		return asString
	}
	return code + asString + "\033[0m"
}

func ConsoleSize() (int, int) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 24, 80 // Falls back to 24x80 when stdout isn't a terminal (piped, redirected, CI)
	}
	return height, width
}

// Forever - Loop forever until a max iteration count is reached
func Forever(max int, fn func(f func())) error {
	var quit bool
	var iterations int
	for quit != true {
		iterations++
		if iterations > max {
			return errors.New("maximum iterations")
		}
		fn(func() {
			quit = true
		})
	}
	return nil
}

// AllPossibleCombinations generates all possible sequences of the specified length
// using elements from the provided slice. It effectively computes the Cartesian
// product of the items with themselves.
//
// Example: length=2, items=[1, 2]
// Returns: [[1, 1], [1, 2], [2, 1], [2, 2]]
//
// Note: Items can be reused, and order matters (e.g., [A, B] is distinct from [B, A]).
// Warning: The result size grows exponentially (len(items) ^ length).
func AllPossibleCombinations[V any](length int, items []V) [][]V {
	// Initialize a slice to store all combinations
	var allCombinations [][]V

	// Helper function to generate combinations recursively
	var recursiveFn func(curr []V)
	recursiveFn = func(curr []V) {
		// If we have the desired number of combinations, add to allCombinations
		if len(curr) == length {
			allCombinations = append(allCombinations, append([]V{}, curr...))
			return
		}

		// Recursively explore all possible operators for the next position
		for _, item := range items {
			curr = append(curr, item)
			recursiveFn(curr)
			curr = curr[:len(curr)-1] // Backtrack to the previous state
		}
	}

	// Start the backtracking process with an empty initial combination
	recursiveFn([]V{})

	return allCombinations
}

func GetRange[N Number](start N, end N) []N {
	var result []N
	for i := start; i <= end; i++ {
		result = append(result, i)
	}
	return result
}

func ForRange[N Number](start N, end N, fn func(i N)) {
	for i := start; i <= end; i++ {
		fn(i)
	}
}

func InRange[N Number](value N, start N, end N) bool {
	return value >= start && value <= end
}

// ParseIntList - convert "1,2,3" string to []int
func ParseIntList(s string) []int {
	parts := strings.Split(s, ",")
	var nums []int
	for _, p := range parts {
		if val, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
			nums = append(nums, val)
		}
	}
	return nums
}
