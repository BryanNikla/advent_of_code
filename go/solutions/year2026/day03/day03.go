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
func part1(input string) int {
	m := utils.LinesToByteMatrix(utils.GetLines(input))
	w, h := utils.MatrixDimensions(m)
	count := 0

	// Treat every TREE as the top-left corner of a possible square.
	// Scan right along its row for a top-right TREE; d (side length) is then fixed. The bottom corners must be d rows down

	utils.EachMatrix(m, func(value byte, cords utils.Coordinates, _ [][]byte) {
		if !isTree(m, cords.X, cords.Y) {
			return
		}
		for x2 := cords.X + 1; x2 < w; x2++ {
			sideLength := x2 - cords.X
			if cords.Y+sideLength >= h {
				break // anything wider would also run off the bottom
			}
			right := isTree(m, x2, cords.Y)
			bottomRight := isTree(m, x2, cords.Y+sideLength)
			bottomLeft := isTree(m, cords.X, cords.Y+sideLength)
			if right && bottomRight && bottomLeft {
				count++
			}
		}
	})

	return count
}

// part2 - Count the number of squares that can be formed by trees in the matrix, accepting of rotations of the square.
func part2(input string) int {
	m := utils.LinesToByteMatrix(utils.GetLines(input))
	count := 0

	// ALL tree positions
	var trees []utils.Coordinates
	utils.EachMatrix(m, func(value byte, c utils.Coordinates, _ [][]byte) {
		if value == TREE {
			trees = append(trees, c)
		}
	})

	// For every PAIR of trees (A, B) assume they are two corners of a square forming one side.
	// Then determine where the other two trees would be, then check if they are trees.
	for _, A := range trees {
		for _, B := range trees {
			if A == B {
				continue // Skip if same tree
			}

			// NOT a position -- Difference between the two trees
			step := utils.Coordinates{
				X: B.X - A.X,
				Y: B.Y - A.Y,
			}

			// NOT a position -- step from above but rotated 90 degrees
			acrossStep := utils.Coordinates{X: -step.Y, Y: step.X}

			// Positions other trees would be
			C := utils.Coordinates{X: B.X + acrossStep.X, Y: B.Y + acrossStep.Y}
			D := utils.Coordinates{X: A.X + acrossStep.X, Y: A.Y + acrossStep.Y}

			if isTree(m, C.X, C.Y) && isTree(m, D.X, D.Y) {
				count++
			}
		}
	}

	// NOTE: Each square would be found 4 times. Divide by 4 to get distinct squares.
	return count / 4
}
