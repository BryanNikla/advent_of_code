package year2026

import (
	"advent_of_code/registry"
	"advent_of_code/utils"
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

func getOccurenceMap[T comparable](elements []T) map[T]int {
	occurences := make(map[T]int)
	for _, elem := range elements {
		occurences[elem]++
	}
	return occurences
}

func getInOccurenceMap[T comparable](occurences map[T]int, count int, getLeast bool) []T {
	// Make a return slice of the elements to be returned, sized for count.
	s := make([]T, count)

	for i := range s {
		currCount := 0
		var currElem T

		// Find the min/max element
		for elem, count := range occurences {
			if getLeast { // Get the LEAST frequent occurence
				if currCount == 0 || count < currCount {
					currCount = count
					currElem = elem
				}
			} else { // Get the MOST frequent occurence
				if count > currCount {
					currCount = count
					currElem = elem
				}
			}
		}

		// Assign the found element to the return slice.
		s[i] = currElem

		// Remove the found element from the occurences map to avoid finding it again.
		delete(occurences, currElem)
	}
	return s
}

func day1part1(input string) int {
	var occurences = make(map[int]int)
	for _, s := range utils.GetLines(input) {
		n, _ := strconv.Atoi(s)
		occurences[n]++
	}

	top3 := getInOccurenceMap(occurences, 3, false)
	return utils.Multiply(top3[0], top3[1], top3[2])
}

func day1part2(input string) int {
	var occurences = make(map[int]int)
	for _, s := range utils.GetLines(input) {
		n, _ := strconv.Atoi(s)
		occurences[n]++
	}
	least3 := getInOccurenceMap(occurences, 3, true)
	return utils.Multiply(least3[0], least3[1], least3[2])
}
