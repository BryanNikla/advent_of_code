package utils

import (
	"fmt"
	"slices"
	"strings"

	"advent_of_code/internal/console"
)

type Coordinates struct {
	ID int // Optional ID field for identification
	X  int
	Y  int
}

func (c Coordinates) MoveEast(distance int) Coordinates {
	return Coordinates{X: c.X + distance, Y: c.Y}
}
func (c Coordinates) MoveNorth(distance int) Coordinates {
	return Coordinates{X: c.X, Y: c.Y + distance}
}
func (c Coordinates) MoveWest(distance int) Coordinates {
	return Coordinates{X: c.X - distance, Y: c.Y}
}
func (c Coordinates) MoveSouth(distance int) Coordinates {
	return Coordinates{X: c.X, Y: c.Y - distance}
}
func (c Coordinates) MoveNorthEast(distance int) Coordinates {
	return Coordinates{X: c.X + distance, Y: c.Y + distance}
}
func (c Coordinates) MoveSouthEast(distance int) Coordinates {
	return Coordinates{X: c.X + distance, Y: c.Y - distance}
}
func (c Coordinates) MoveSouthWest(distance int) Coordinates {
	return Coordinates{X: c.X - distance, Y: c.Y - distance}
}
func (c Coordinates) MoveNorthWest(distance int) Coordinates {
	return Coordinates{X: c.X - distance, Y: c.Y + distance}
}

func VisualizeMatrix[V any, M ~[][]V](matrix M, colored []Coordinates) {
	fmt.Print("\n")
	for yy, row := range matrix {
		for xx, element := range row {
			c := Coordinates{X: xx, Y: yy}
			if slices.Contains(colored, c) {
				fmt.Print(console.Color("red", element))
			} else {
				fmt.Print(element)
			}
		}
		fmt.Print("\n")
	}
	fmt.Print("\n")
}

func MatrixDimensions[V any, M ~[][]V](matrix M) (width int, height int) {
	if len(matrix) == 0 {
		return 0, 0
	}
	return len(matrix[0]), len(matrix)
}

func CloneMatrix[V any, M ~[][]V](matrix M) M {
	newMatrix := make([][]V, len(matrix))
	for i := range matrix {
		newMatrix[i] = make([]V, len(matrix[i]))
		copy(newMatrix[i], matrix[i])
	}
	return newMatrix
}

func SetAtMatrixPosition[V any, M ~[][]V](matrix M, coordinates Coordinates, value V) {
	matrix[coordinates.Y][coordinates.X] = value
}

func CallAtCords[V any, M ~[][]V](matrix M, cords Coordinates, fn func(V, Coordinates, M)) {
	if cords.X < 0 || cords.Y < 0 {
		return
	}
	if len(matrix) <= cords.Y {
		return
	}
	if len(matrix[cords.Y]) <= cords.X {
		return
	}

	fn(matrix[cords.Y][cords.X], cords, matrix)
}

func EachMatrix[V any, M ~[][]V](matrix M, fn func(V, Coordinates, M)) {
	for y, row := range matrix {
		for x := range row {
			cords := Coordinates{X: x, Y: y}
			fn(GetValueAtCords(matrix, cords), cords, matrix)
		}
	}
}

// EachSurroundingInMatrix - Calls function fn for every coordinate surrounding a set of cords in a matrix
func EachSurroundingInMatrix[Val any, M ~[][]Val](matrix M, cords Coordinates, fn func(Val, Coordinates, M)) {
	directions := []Coordinates{
		{X: 0, Y: -1}, {X: 0, Y: 1}, {X: -1, Y: 0}, {X: 1, Y: 0}, // Cardinals
		{X: -1, Y: -1}, {X: 1, Y: 1}, {X: -1, Y: 1}, {X: 1, Y: -1}, // Diagonals
	}

	for _, dir := range directions {
		CallAtCords(matrix, Coordinates{
			X: cords.X + dir.X,
			Y: cords.Y + dir.Y,
		}, fn)
	}
}

func EachSurroundingCardinalInMatrix[Val any, M [][]Val](matrix M, cords Coordinates, fn func(Val, Coordinates, M)) {
	CallAtCords(matrix, cords.MoveNorth(1), fn)
	CallAtCords(matrix, cords.MoveSouth(1), fn)
	CallAtCords(matrix, cords.MoveEast(1), fn)
	CallAtCords(matrix, cords.MoveWest(1), fn)
}

func IsLastColOfMatrix[V any, M ~[][]V](matrix M, cords Coordinates) bool {
	return cords.Y == len(matrix[cords.X])-1
}

// GetValueAtCords - Return value present at matrix coordinates.
// Handles invalid coordinates gracefully by returning the default value for the expected type of value
func GetValueAtCords[V any, M ~[][]V](matrix M, cords Coordinates) V {
	defer func() V {
		recover()
		var defaultValue V
		return defaultValue
	}()
	return matrix[cords.Y][cords.X]
}

// LinesToCharacterMatrix - Return a matrix of individual string characters from a slice of strings (lines)
func LinesToCharacterMatrix(lines []string) [][]string {
	var matrix [][]string
	for _, line := range slices.Backward(lines) {
		matrix = append(matrix, strings.Split(line, ""))
	}

	return matrix
}

func LinesToByteMatrix(lines []string) [][]byte {
	var matrix [][]byte
	for _, line := range slices.Backward(lines) {
		matrix = append(matrix, []byte(line))
	}

	return matrix
}
