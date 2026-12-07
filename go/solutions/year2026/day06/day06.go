package day06

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"advent_of_code/registry"
	"advent_of_code/utils"
)

func init() {
	registry.Register(registry.Day{
		Year: 2026, Day: 6,
		Part1: registry.Expect(part1, 6),
		// Part2: registry.Expect(part2, 0),
	})
}

var lineExp = regexp.MustCompile(`^(\d+)-(\d+(?:,\d+)*)$`)

func part1(input string) int {

	// Links is a map of lightID -> map[linkedLightID]bool
	links := make(map[int]map[int]bool)

	connect := func(a, b int) {
		if links[a] == nil {
			links[a] = make(map[int]bool)
		}
		links[a][b] = true
	}

	// Parse input into all starting links
	for _, line := range utils.GetLines(input) {
		match := lineExp.FindStringSubmatch(line)
		lightID, _ := strconv.Atoi(match[1])

		for s := range strings.SplitSeq(match[2], ",") {
			linkedID, _ := strconv.Atoi(s)
			connect(lightID, linkedID)
			connect(linkedID, lightID)
		}
	}

	// Find center by removing all lights on the outside (those with < 4 links) until only the center light remains
	// This makes a hard assumption that there is only one center light [based on puzzle]
	for len(links) > 1 {
		var outer []int
		for light, neighbors := range links {
			if len(neighbors) < 4 {
				outer = append(outer, light)
			}
		}

		if len(outer) == 0 {
			panic(fmt.Sprintf("no outer layer found, %d lights left", len(links)))
		}

		for _, light := range outer {
			for neighbor := range links[light] {
				delete(links[neighbor], light)
			}
		}
		for _, light := range outer {
			delete(links, light)
		}
	}

	for light := range links {
		return light
	}
	return 0
}

func part2(input string) int {
	// TODO: Solve part 2. Completely different than part 1 unfortunately
	return 0
}
