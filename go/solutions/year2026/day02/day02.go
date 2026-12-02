package day02

import (
	"advent_of_code/registry"
	"strings"
)

func init() {
	registry.Register(registry.Day{
		Year: 2026, Day: 2,
		Part1: registry.Expect(part1, 16),
		Part2: registry.Expect(part2, 103),
	})
}

// Pattern which repeats indefinately
const PATTERN = "roygbv"

// Provided explicity from puzzle description
const STARTING_POSITION = "r"

func part1(input string) int {
	program := strings.Split(input, "")
	return runProgram(program, STARTING_POSITION)
}

func part2(input string) int {
	program := strings.Split(input, "")

	// Count the occurrences of each color in the program.
	// All occurrences will be used to reconstruct the program in the ideal order.
	occurences := map[string]int{}
	for _, color := range program {
		occurences[color]++
	}

	newProgram := make([]string, 0, len(program))

	// Reorder the program based on the ideal order of colors.
	// Append occurences[color] times for each color (so in those cases it wraps around the pattern)
	for _, color := range getIdealOrder(PATTERN, STARTING_POSITION) {
		for range occurences[color] {
			newProgram = append(newProgram, color)
		}
	}

	return runProgram(newProgram, STARTING_POSITION)
}

// runProgram calculates the total distance traveled through the color pattern for the given program sequence.
func runProgram(program []string, startAt string) int {
	distance := 0
	currentIdx := strings.Index(PATTERN, startAt)
	for _, next := range program {
		nextIdx := strings.Index(PATTERN, next)
		diff := nextIdx - currentIdx
		if diff <= 0 {
			diff += len(PATTERN)
		}
		distance += diff
		currentIdx = nextIdx
	}
	return distance
}

// getIdealOrder returns the ideal order of colors starting from the given start position and moving backwards through the pattern.
// The "ideal order" is whatever order of colors maximizes the distance traveled through the pattern when starting at the given start position.
// NOTE: The best first move is the starting point itself, as it maximizes the initial distance traveled through the pattern. (a full cycle)
func getIdealOrder(pattern, startAt string) []string {
	order := make([]string, 0, len(pattern))
	currentIdx := strings.Index(pattern, startAt)
	for range len(pattern) {
		order = append(order, string(pattern[currentIdx]))
		currentIdx--
		if currentIdx < 0 {
			currentIdx = len(pattern) - 1
		}
	}
	return order
}
