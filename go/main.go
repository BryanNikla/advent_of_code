package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"

	"advent_of_code/registry"
	"advent_of_code/utils"

	// Import year packages to register them
	_ "advent_of_code/solutions/year2023"
	_ "advent_of_code/solutions/year2024"
	_ "advent_of_code/solutions/year2025"
	_ "advent_of_code/solutions/year2026"
)

var DefaultYear = time.Now().Year()

func main() {
	year := flag.Int("year", -1, "The year of AoC to run")
	day := flag.Int("day", -1, "The specific day to run (0 for all)")
	flag.Parse()
	introduction()
	userInput(day, year)
	solve(*day, *year)
}

func introduction() {
	printHolidayHr()
	fmt.Println("🎄", utils.ColorText("green", "Advent of Code"), "🎅")
	printHolidayHr()
	fmt.Println(utils.ColorText("cyan", "https://adventofcode.com/"))
	fmt.Print(utils.ColorText("cyan", "Code By: Bryan Nikla"))
	fmt.Println()
}

func userInput(day *int, year *int) {
	reader := bufio.NewReader(os.Stdin)
	if *year == -1 {
		fmt.Println(utils.ColorText("red", fmt.Sprintf("\n\nEnter the year (default %d):", DefaultYear)))
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		if text == "" {
			*year = DefaultYear
		} else {
			y, err := strconv.Atoi(text)
			if err != nil {
				printIssue(fmt.Sprintf("Invalid input '%s', using default %d", text, DefaultYear))
				*year = DefaultYear
			} else {
				*year = y
			}
		}
	}
	if *day == -1 {
		fmt.Println(utils.ColorText("red", "\nEnter the day (default All):"))
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		var defaultDay = 0 // 0 means all days
		if text == "" {
			*day = defaultDay
		} else {
			d, err := strconv.Atoi(text)
			if err != nil {
				printIssue(fmt.Sprintf("Invalid input '%s', running all days", text))
				*day = defaultDay
			} else {
				*day = d
			}
		}
	}
}

func solve(day int, year int) {
	days, err := daysToRun(year, day)
	if err != nil {
		printIssue(err.Error())
		os.Exit(1)
	}

	colorCycle := utils.NewColorCycle()
	for _, d := range days {
		lines := []string{
			fmt.Sprintf("Day %d", d),
			fmt.Sprintf("https://adventofcode.com/%d/day/%d", year, d),
		}
		results, err := registry.Registry.Run(year, d)
		if err != nil {
			lines = append(lines, err.Error())
		}
		for i, result := range results {
			lines = append(lines, formatPartOutcome(i+1, result))
		}
		printContents(colorCycle.NextColor(), lines)
	}
}

// daysToRun - Resolve the requested year/day (day 0 = all) to registered days, or explain what's available
func daysToRun(year int, day int) ([]int, error) {
	days := registry.Registry.Days(year)
	if len(days) == 0 {
		return nil, fmt.Errorf("no solutions for %d. Available years: %s", year, joinInts(registry.Registry.Years()))
	}
	if day == 0 {
		return days, nil
	}
	if !slices.Contains(days, day) {
		return nil, fmt.Errorf("no solution for %d day %d. Available days: %s", year, day, joinInts(days))
	}
	return []int{day}, nil
}

func joinInts(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ", ")
}

func formatPartOutcome(part int, result registry.Result) string {
	switch {
	case !result.Solved:
		return fmt.Sprintf("Part %d: — not solved yet", part)
	case result.Err != nil:
		return fmt.Sprintf("Part %d: 💥 %v", part, result.Err)
	case result.Correct:
		return fmt.Sprintf("Part %d: ✅", part)
	default:
		return fmt.Sprintf("Part %d: ❌", part)
	}
}

func printHolidayHr() {
	_, width := utils.ConsoleSize()
	dashes := min(width-5, 80)
	var sb strings.Builder
	for i := range dashes {
		if i%2 == 0 {
			sb.WriteString(utils.ColorText("red", "-"))
		} else {
			sb.WriteString(utils.ColorText("green", "-"))
		}
	}
	fmt.Println(sb.String())
}

func printContents(color string, contents []string) {
	fmt.Println()
	for _, line := range contents {
		fmt.Println(utils.ColorText(color, "|"), utils.ColorText(color, line))
	}
}

func printIssue(message string) {
	fmt.Println(utils.ColorText("red", fmt.Sprintf("\n⚠️ %s", message)))
}
