package year2024

import (
	"regexp"
	"strings"

	"advent_of_code/registry"
	"advent_of_code/utils"
)

func init() {
	registry.Register(registry.Day{
		Year: 2024, Day: 3,
		Part1: registry.Expect(day3part1, 161),
		Part2: registry.Expect(day3part2, 48),
	})
}

func day3part1(input string) int {
	r := regexp.MustCompile(`mul\(([0-9]*),([0-9]*)\)`)
	matches := r.FindAllStringSubmatch(input, -1)
	return utils.Reduce(matches, func(total int, match []string, _ int) int {
		return total + (utils.StringToInteger(match[1]) * utils.StringToInteger(match[2]))
	})
}

func day3part2(input string) int {
	r := regexp.MustCompile(`mul\(([0-9]*),([0-9]*)\)`)
	matches := r.FindAllStringSubmatch(input, -1)
	return utils.Reduce(r.FindAllStringIndex(input, -1), func(total int, matchIndexes []int, i int) int {
		precedingString := input[0:matchIndexes[0]]
		reversed := utils.ReverseString(precedingString)
		dont := strings.Index(reversed, ")(t'nod")
		do := strings.Index(reversed, ")(od")
		if dont == do || (dont > do && do != -1) {
			match := matches[i]
			return total + (utils.StringToInteger(match[1]) * utils.StringToInteger(match[2]))
		}
		return total
	})
}
