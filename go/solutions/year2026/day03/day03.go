package day03

import (
	"advent_of_code/registry"
	"advent_of_code/utils"
)

func init() {
	registry.Register(registry.Day{
		Year: 2026, Day: 3,
		Part1: registry.Expect(part1, 2),
		Part2: registry.Expect(part2, 6),
	})
}

const TREE = '#'

// isTree - Check if the given coordinates of a given matrix have a TREE
func isTree(m [][]byte, x, y int) bool {
	return utils.GetValueAtCords(m, utils.Coordinates{X: x, Y: y}) == TREE
}

// part1 - Count the number of squares that can be formed by trees in the matrix, strictly aligned with the matrix axes.
//
//	A square is defined by its four corners being trees, and its sides being parallel to the matrix axes.
func part1(input string) int {
	matrix := utils.LinesToByteMatrix(utils.GetLines(input))
	count := 0

	w := len(matrix[0])
	h := len(matrix)

	// Treat every TREE as the top-left corner of a possible square.
	// Scan right along its row for a top-right TREE; d (side length) is then fixed. The bottom corners must be d rows down

	for y := range h {
		for x := range w {
			if !isTree(matrix, x, y) {
				continue
			}
			for x2 := x + 1; x2 < w; x2++ {
				sideLength := x2 - x
				if y+sideLength >= h {
					break // anything wider would also run off the bottom
				}
				if isTree(matrix, x2, y) && isTree(matrix, x, y+sideLength) && isTree(matrix, x2, y+sideLength) {
					count++
				}
			}
		}
	}

	return count
}

// part2 - Count the number of squares that can be formed by trees in the matrix, accepting of rotations of the square.
func part2(input string) int {
	_ = utils.LinesToByteMatrix(utils.GetLines(input))
	count := 0

	// TODO: Solve
	return count
}
