package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"advent_of_code/internal/console"
	"advent_of_code/internal/runner"

	// Import year packages to register them
	_ "advent_of_code/solutions/year2023"
	_ "advent_of_code/solutions/year2024"
	_ "advent_of_code/solutions/year2025"
	_ "advent_of_code/solutions/year2026"
)

func main() {
	year := flag.Int("year", latestEventYear(), "The year of AoC to run")
	day := flag.Int("day", 0, "The specific day to run (0 for all)")
	flag.Parse()

	introduction()
	promptForMissingFlags(year, day)
	if !runner.Run(*year, *day) {
		os.Exit(1)
	}
}

// latestEventYear - The most recent AoC event: this year from December on, otherwise last year
func latestEventYear() int {
	now := time.Now()
	if now.Month() < time.December {
		return now.Year() - 1
	}
	return now.Year()
}

func introduction() {
	console.PrintRule()
	fmt.Println("🎄", console.Color("green", "Advent of Code"), "🎅")
	console.PrintRule()
	fmt.Println(console.Color("cyan", "https://adventofcode.com/"))
	fmt.Println(console.Color("cyan", "Code By: Bryan Nikla"))
}

// promptForMissingFlags - Ask for year/day when they weren't passed as flags.
// Only prompts when stdin is a terminal, so piped/scripted runs just use the flag defaults.
func promptForMissingFlags(year *int, day *int) {
	if !console.IsInteractive() {
		return
	}
	passed := map[string]bool{}
	flag.Visit(func(f *flag.Flag) { passed[f.Name] = true })

	reader := bufio.NewReader(os.Stdin)
	if !passed["year"] {
		*year = promptInt(reader, fmt.Sprintf("Enter the year (default %d):", *year), *year)
	}
	if !passed["day"] {
		*day = promptInt(reader, "Enter the day (default All):", *day)
	}
}

func promptInt(reader *bufio.Reader, question string, fallback int) int {
	fmt.Println(console.Color("red", "\n"+question))
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)
	if text == "" {
		return fallback
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		console.PrintIssue(fmt.Sprintf("Invalid input '%s', using the default", text))
		return fallback
	}
	return n
}
