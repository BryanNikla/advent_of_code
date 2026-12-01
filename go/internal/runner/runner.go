// Package runner - Runs registered solutions and prints the results table.
package runner

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"advent_of_code/internal/console"
	"advent_of_code/registry"
)

// Width of each answer column. Longer answers still print, they just push the row out.
const answerWidth = 18

// Run - Run the requested days (day 0 = all), print one row per day plus a summary. Returns false if anything failed.
func Run(year int, day int) bool {
	days, err := daysToRun(year, day)
	if err != nil {
		console.PrintIssue(err.Error())
		return false
	}

	url := fmt.Sprintf("https://adventofcode.com/%d", year)
	if day != 0 {
		url = fmt.Sprintf("%s/day/%d", url, day)
	}
	fmt.Printf("\n%s · %s\n\n", console.Color("green", year), console.Color("cyan", url))

	var tally summary
	for _, d := range days {
		results, err := registry.Registry.Run(year, d)
		if err != nil {
			console.PrintIssue(err.Error())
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
	row := console.Color("cyan", label) + "   "
	for i, result := range results {
		row += formatCell(result) + "  "
		elapsed += result.Duration
		if detail := formatDetail(i+1, result); detail != "" {
			details = append(details, detail)
		}
	}
	row += console.Color("gray", fmt.Sprintf("%8s", formatDuration(elapsed)))
	fmt.Println(row)

	indent := strings.Repeat(" ", len(label)+3)
	for _, detail := range details {
		fmt.Println(indent + console.Color("red", detail))
	}
}

// formatCell - "✅ 3", "❌ 0", "💥 error", or "—", padded to a fixed width so the columns line up.
// Padding is applied before coloring, since ANSI codes would throw off the width.
func formatCell(result registry.Result) string {
	switch {
	case !result.Solved:
		return "   " + console.Color("gray", pad("—"))
	case result.Err != nil:
		return "💥 " + console.Color("red", pad("error"))
	case result.Correct:
		return "✅ " + pad(fmt.Sprint(result.Answer))
	default:
		return "❌ " + console.Color("red", pad(fmt.Sprint(result.Answer)))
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
	console.PrintRule()
	fmt.Println(console.Color(color, strings.Join(parts, " · ")))
}

func joinInts(nums []int) string {
	parts := make([]string, len(nums))
	for i, n := range nums {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, ", ")
}
