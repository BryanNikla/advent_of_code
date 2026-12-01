package year2026

import (
	"advent_of_code/registry"
	"advent_of_code/utils"
	"cmp"
	"slices"
	"strconv"
)

func init() {
	registry.RegisterSolution(2026, 1, func() utils.Solution {
		input1, input2 := utils.GetInput(2026, 1)
		return utils.Solution{
			Day:   1,
			Test1: day1part1(input1) == 186276,
			Test2: day1part2(input2) == 193050,
		}
	})
}

func getInOccurenceMap[T comparable](occurences map[T]int, x int, getLeast bool) []T {
	// Extract the keys from the occurrence map.
	keys := make([]T, 0, len(occurences))
	for k := range occurences {
		keys = append(keys, k)
	}
	// Sort the keys based on their occurrence frequency.
	slices.SortFunc(keys, func(a, b T) int {
		if getLeast {
			return cmp.Compare(occurences[a], occurences[b])
		}
		return cmp.Compare(occurences[b], occurences[a])
	})
	// Return the top X elements based on their occurrence frequency.
	return slices.Clone(keys[:x])
}

func day1part1(input string) int {
	var occurences = make(map[int]int)
	for _, s := range utils.GetLines(input) {
		n, _ := strconv.Atoi(s)
		occurences[n]++
	}
	top3 := getInOccurenceMap(occurences, 3, false)
	return utils.Multiply(top3...)
}

func day1part2(input string) int {
	var occurences = make(map[int]int)
	for _, s := range utils.GetLines(input) {
		n, _ := strconv.Atoi(s)
		occurences[n]++
	}
	least3 := getInOccurenceMap(occurences, 3, true)
	return utils.Multiply(least3...)
}
