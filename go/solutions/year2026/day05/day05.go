package day05

import (
	"advent_of_code/registry"
	"advent_of_code/utils"
	"math"
	"regexp"
	"strconv"
	"strings"
)

func init() {
	registry.Register(registry.Day{
		Year: 2026, Day: 5,
		Part1: registry.Expect(part1, 4268),
		Part2: registry.Expect(part2, 35332647),
	})
}

var APPEND = regexp.MustCompile(`\[(\d+)\]`)
var MULTIPLY = regexp.MustCompile(`\[\*(\d+)\]`)
var DIVIDE = regexp.MustCompile(`\[/(\d+)\]`)
var REPLACE_ALL = regexp.MustCompile(`\[(\d+)->(\d+)\]`)
var OCTAL = regexp.MustCompile(`\[oct\]`)
var BACKSPACE = regexp.MustCompile(`\[bksp\]`)

// Treating value as a string, append the number to the end of the current value. If value is 0, return just the number itself.
func handleAppend(match []string, value int) int {
	n, _ := strconv.Atoi(match[1])
	if value == 0 {
		return n
	}
	S := strconv.Itoa(value)
	S += strconv.Itoa(n)
	i, _ := strconv.Atoi(S)
	return i
}

// handleMultiply multiplies the current value by the number specified in the match.
func handleMultiply(match []string, value int) int {
	n, _ := strconv.Atoi(match[1])
	return value * n
}

// handleDivide divides the current value by the number specified in the match, rounded down.
func handleDivide(match []string, value int) int {
	n, _ := strconv.Atoi(match[1])
	return int(math.Floor(float64(value) / float64(n)))
}

// Treating value as a string, replace all instnaces of match[1] with match[2]
func handleReplaceAll(match []string, value int) int {
	S := strconv.Itoa(value)
	old := match[1]
	new := match[2]
	S = strings.ReplaceAll(S, old, new)
	i, _ := strconv.Atoi(S)
	return i
}

// handleOctal converts the current value to its octal representation and returns it as an integer.
func handleOctal(_ []string, value int) int {
	S := strconv.FormatInt(int64(value), 8)
	i, _ := strconv.Atoi(S)
	return i
}

// Treating value as a string, replace last character with nothing. If value is 0, return 0.
func handleBackspace(_ []string, value int) int {
	if value == 0 {
		return 0
	}
	S := strconv.Itoa(value)
	S = S[:len(S)-1]
	i, _ := strconv.Atoi(S)
	return i
}

var EXECUTION_MAP = map[*regexp.Regexp]func([]string, int) int{
	APPEND:      handleAppend,
	MULTIPLY:    handleMultiply,
	DIVIDE:      handleDivide,
	REPLACE_ALL: handleReplaceAll,
	OCTAL:       handleOctal,
	BACKSPACE:   handleBackspace,
}

func generateButtons(input string) map[string]func(int) int {
	buttons := make(map[string]func(int) int)

	// Iterate over all matches of [ ] in the input and map them to their corresponding handlers, creating the actual 'buttons'
	for _, match := range regexp.MustCompile(`\[(.*?)\]`).FindAllStringSubmatch(input, -1) {
		fullPart := match[0]
		for exp, handler := range EXECUTION_MAP {
			if sub := exp.FindStringSubmatch(fullPart); sub != nil {
				h := handler
				buttons[fullPart] = func(value int) int {
					return h(sub, value)
				}
				break
			}
		}
	}

	return buttons
}

func part1(input string) int {
	buttons := generateButtons(input)

	seen := make(map[int]bool)
	total := 0

	// Brute force simluation of pressing every combination of 3 buttons
	for b1 := range buttons {
		for b2 := range buttons {
			for b3 := range buttons {
				result := 0
				result = buttons[b1](result) // Press button 1
				result = buttons[b2](result) // Press button 2
				result = buttons[b3](result) // Press button 3

				if _, exists := seen[result]; !exists {
					seen[result] = true
					total += result
				}
			}
		}
	}

	return utils.SumMapKeys(seen)
}

func part2(input string) int {
	buttons := generateButtons(input)

	seen := make(map[int]any)

	// PART 2 NOTE / CONDITION: CANNOT EXCEED 4 DIGITS. FIND EVER POSSIBLE RESULT WITH UNLIMITED PRESSES.
	// If a button press would result in the result changing to something greater than 9999
	// it does nothing and result stays the same.

	// "Queue" of 'starting points' to explore all reachable results from. Start the queue with the initial value 0.
	// This will never go infinite because of the <=9999 constraint.
	queue := []int{0}

	for len(queue) > 0 {
		current := queue[0] // The thing we're this iteration is exploring from
		queue = queue[1:]   // Remove what we're checking from the queue

		// Try pressing each button from the current state and enqueue any new results
		for _, handler := range buttons {
			next := handler(current)
			if next > 9999 {
				next = current
			}
			if _, exists := seen[next]; !exists {
				seen[next] = true
				queue = append(queue, next)
			}
		}
	}

	return utils.SumMapKeys(seen)
}
