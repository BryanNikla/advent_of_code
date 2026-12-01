package year2026

import (
	"cmp"
	"slices"
	"strconv"

	"advent_of_code/registry"
	"advent_of_code/utils"
)

func init() {
	registry.Register(registry.Day{
		Year: 2026, Day: 1,
		Part1: registry.Expect(day1part1, 186276),
		Part2: registry.Expect(day1part2, 193050),
	})
}

func getInOccurrenceMap[T comparable](occurrences map[T]int, x int, getLeast bool) []T {
	// Extract the keys from the occurrence map.
	keys := make([]T, 0, len(occurrences))
	for k := range occurrences {
		keys = append(keys, k)
	}
	// Sort the keys based on their occurrence frequency.
	slices.SortFunc(keys, func(a, b T) int {
		if getLeast {
			return cmp.Compare(occurrences[a], occurrences[b])
		}
		return cmp.Compare(occurrences[b], occurrences[a])
	})
	// Return the top X elements based on their occurrence frequency.
	return slices.Clone(keys[:x])
}

func day1part1(input string) int {
	var occurrences = make(map[int]int)
	for _, s := range utils.GetLines(input) {
		n, _ := strconv.Atoi(s)
		occurrences[n]++
	}
	top3 := getInOccurrenceMap(occurrences, 3, false)
	return utils.Multiply(top3...)
}

func day1part2(input string) int {
	var occurrences = make(map[int]int)
	for _, s := range utils.GetLines(input) {
		n, _ := strconv.Atoi(s)
		occurrences[n]++
	}
	least3 := getInOccurrenceMap(occurrences, 3, true)
	return utils.Multiply(least3...)
}
