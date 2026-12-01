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

	"golang.org/x/term"

	"advent_of_code/registry"
	"advent_of_code/utils"

	// Import year packages to register them
	_ "advent_of_code/solutions/year2023"
	_ "advent_of_code/solutions/year2024"
	_ "advent_of_code/solutions/year2025"
	_ "advent_of_code/solutions/year2026"
)

// Width of each answer column. Longer answers still print, they just push the row out.
const answerWidth = 18

func main() {
	year := flag.Int("year", latestEventYear(), "The year of AoC to run")
	day := flag.Int("day", 0, "The specific day to run (0 for all)")
	flag.Parse()

	introduction()
	promptForMissingFlags(year, day)
	if !solve(*year, *day) {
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
	printHolidayHr()
	fmt.Println("🎄", utils.ColorText("green", "Advent of Code"), "🎅")
	printHolidayHr()
	fmt.Println(utils.ColorText("cyan", "https://adventofcode.com/"))
	fmt.Println(utils.ColorText("cyan", "Code By: Bryan Nikla"))
}

// promptForMissingFlags - Ask for year/day when they weren't passed as flags.
// Only prompts when stdin is a terminal, so piped/scripted runs just use the flag defaults.
func promptForMissingFlags(year *int, day *int) {
	if !term.IsTerminal(int(os.Stdin.Fd())) {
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
	fmt.Println(utils.ColorText("red", "\n"+question))
	text, _ := reader.ReadString('\n')
	text = strings.TrimSpace(text)
	if text == "" {
		return fallback
	}
	n, err := strconv.Atoi(text)
	if err != nil {
		printIssue(fmt.Sprintf("Invalid input '%s', using the default", text))
		return fallback
	}
	return n
}

// solve - Run the requested days, print one row per day plus a summary. Returns false if anything failed.
func solve(year int, day int) bool {
	days, err := daysToRun(year, day)
	if err != nil {
		printIssue(err.Error())
		return false
	}

	url := fmt.Sprintf("https://adventofcode.com/%d", year)
	if day != 0 {
		url = fmt.Sprintf("%s/day/%d", url, day)
	}
	fmt.Printf("\n%s · %s\n\n", utils.ColorText("green", year), utils.ColorText("cyan", url))

	var tally summary
	for _, d := range days {
		results, err := registry.Registry.Run(year, d)
		if err != nil {
			printIssue(err.Error())
			tally.failed++
			continue
		}
		printDay(d, results)
		tally.add(results)
	}
	tally.print()
	return tally.failed == 0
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

// printDay - One row per day: "Day  1   ✅ 3   ✅ 6   0.2ms",
// followed by an indented detail line for any part that failed or errored.
func printDay(day int, results [2]registry.Result) {
	label := fmt.Sprintf("Day %2d", day)
	var details []string
	var elapsed time.Duration
	row := utils.ColorText("cyan", label) + "   "
	for i, result := range results {
		row += formatCell(result) + "  "
		elapsed += result.Duration
		if detail := formatDetail(i+1, result); detail != "" {
			details = append(details, detail)
		}
	}
	row += utils.ColorText("gray", fmt.Sprintf("%8s", formatDuration(elapsed)))
	fmt.Println(row)

	indent := strings.Repeat(" ", len(label)+3)
	for _, detail := range details {
		fmt.Println(indent + utils.ColorText("red", detail))
	}
}

// formatCell - "✅ 3", "❌ 0", "💥 error", or "—", padded to a fixed width so the columns line up.
// Padding is applied before coloring, since ANSI codes would throw off the width.
func formatCell(result registry.Result) string {
	switch {
	case !result.Solved:
		return "   " + utils.ColorText("gray", pad("—"))
	case result.Err != nil:
		return "💥 " + utils.ColorText("red", pad("error"))
	case result.Correct:
		return "✅ " + pad(fmt.Sprint(result.Answer))
	default:
		return "❌ " + utils.ColorText("red", pad(fmt.Sprint(result.Answer)))
	}
}

func formatDetail(part int, result registry.Result) string {
	switch {
	case !result.Solved:
		return ""
	case result.Err != nil:
		return fmt.Sprintf("└ Part %d: %v", part, result.Err)
	case !result.Correct:
		return fmt.Sprintf("└ Part %d: got %v, want %v", part, result.Answer, result.Want)
	default:
		return ""
	}
}

func pad(s string) string {
	return fmt.Sprintf("%-*s", answerWidth, s)
}

func formatDuration(d time.Duration) string {
	switch {
	case d < time.Millisecond:
		return fmt.Sprintf("%dµs", d.Microseconds())
	case d < time.Second:
		return fmt.Sprintf("%.1fms", float64(d)/float64(time.Millisecond))
	default:
		return fmt.Sprintf("%.2fs", d.Seconds())
	}
}

type summary struct {
	passed, failed, unsolved int
	elapsed                  time.Duration
}

func (s *summary) add(results [2]registry.Result) {
	for _, result := range results {
		s.elapsed += result.Duration
		switch {
		case !result.Solved:
			s.unsolved++
		case result.Err == nil && result.Correct:
			s.passed++
		default:
			s.failed++
		}
	}
}

// print - e.g. "47/49 parts passed · 2 failed · 2 not solved · 1.24s"
func (s summary) print() {
	parts := []string{fmt.Sprintf("%d/%d parts passed", s.passed, s.passed+s.failed)}
	if s.failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", s.failed))
	}
	if s.unsolved > 0 {
		parts = append(parts, fmt.Sprintf("%d not solved", s.unsolved))
	}
	parts = append(parts, formatDuration(s.elapsed))

	color := "green"
	if s.failed > 0 {
		color = "red"
	}
	fmt.Println()
	printHolidayHr()
	fmt.Println(utils.ColorText(color, strings.Join(parts, " · ")))
}

func joinInts(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ", ")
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

func printIssue(message string) {
	fmt.Println(utils.ColorText("red", fmt.Sprintf("\n⚠️ %s", message)))
}
