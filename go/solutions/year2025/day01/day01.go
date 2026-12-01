package day01

import (
	"advent_of_code/registry"
	"advent_of_code/utils"
)

func init() {
	registry.Register(registry.Day{
		Year: 2025, Day: 1,
		Part1: registry.Expect(part1, 3),
		Part2: registry.Expect(part2, 6),
	})
}

const (
	left              = "L"
	right             = "R"
	dialStartPosition = 50
	dialDigits        = 100 // 0-99
)

func part1(input string) int {
	lines := utils.GetLines(input)
	var endPositionsAtZero int
	dialPosition := dialStartPosition
	for _, line := range lines {
		direction, distance := lineToDirectionAndDistance(line)
		if direction == right {
			dialPosition = utils.PositiveMod(dialPosition+distance, dialDigits)
		} else if direction == left {
			dialPosition = utils.PositiveMod(dialPosition-distance, dialDigits)
		}
		if dialPosition == 0 {
			endPositionsAtZero++
		}
	}
	return endPositionsAtZero
}

func part2(input string) int {
	lines := utils.GetLines(input)
	var totalVisitsToZero int
	dialPosition := dialStartPosition
	for _, line := range lines {
		direction, distance := lineToDirectionAndDistance(line)
		if direction == right {
			visits, newPos := moveAndCountZeros(dialPosition, distance, dialDigits, false)
			totalVisitsToZero += visits
			dialPosition = newPos
		} else if direction == left {
			visits, newPos := moveAndCountZeros(dialPosition, distance, dialDigits, true)
			totalVisitsToZero += visits
			dialPosition = newPos
		}
	}
	return totalVisitsToZero
}

func lineToDirectionAndDistance(line string) (string, int) {
	direction := line[:1]
	distance := utils.StringToInteger(line[1:])
	return direction, distance
}

func moveAndCountZeros(startPos int, distance int, n int, isMovingLeft bool) (int, int) {
	visits := distance / n
	remainder := distance % n
	var newPos int
	if isMovingLeft {
		newPos = utils.PositiveMod(startPos-remainder, n)
	} else {
		newPos = (startPos + remainder) % n
	}
	if isMovingLeft {
		if startPos > 0 && (startPos-remainder <= 0) {
			visits++
		}
	} else {
		if startPos+remainder >= n {
			visits++
		}
	}
	return visits, newPos
}
