package day04

import (
	"strings"

	"advent_of_code/registry"
	"advent_of_code/utils"
)

func init() {
	registry.Register(registry.Day{
		Year: 2026, Day: 4,
		Part1: registry.Expect(part1, 16),
		Part2: registry.Expect(part2, 16),
	})
}

const WILDCARD = '?'

func isAllWildcards(barcode string) bool {
	for i := 0; i < len(barcode); i++ {
		if barcode[i] != WILDCARD {
			return false
		}
	}
	return true
}

func validInstructions(barcode string) string {
	if isAllWildcards(barcode) {
		// if entire barcode is wildcards, any single instruction works
		return string(WILDCARD)
	}

	barcodeChars := []byte(barcode)

	// Try an ever-expanding pattern size until a valid pattern is found
	for instructionSize := 1; instructionSize < len(barcodeChars); instructionSize++ {
		instructions := make([]byte, instructionSize)
		isValid := true
		// Check this candidate pattern against the barcode
		for barcodePosition, barcodeChar := range barcodeChars {
			if barcodeChar == WILDCARD {
				continue
			}
			// To account for repeating pattern, find position in instructions to check for this barcode character
			instructionIdx := barcodePosition % instructionSize
			if instructions[instructionIdx] == 0 {
				// if this position in the instruction is still empty, assign to current character
				instructions[instructionIdx] = barcodeChar
			} else if instructions[instructionIdx] != barcodeChar {
				// if this position in the instruction is already assigned, but does not match
				// the current character, this pattern is invalid
				isValid = false
				break
			}
		}
		if isValid {
			return string(instructions)
		}
	}

	// if no repeatable pattern found, the entire barcode as-is is the only valid instruction
	return barcode
}

// part1 - Sum the valid instructions for each barcode individually
func part1(input string) int {
	barcodes := utils.GetLines(input)
	count := 0
	for _, barcode := range barcodes {
		count += len(validInstructions(barcode))
	}
	return count
}

// part2 - Sum the valid instructions for all barcodes combined into a single long barcode
func part2(input string) int {
	barcodes := utils.GetLines(input)
	singleBarcode := strings.Join(barcodes, "")
	return len(validInstructions(singleBarcode))
}
