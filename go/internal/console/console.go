// Package console - Terminal output helpers: colors, width, and the holiday divider.
// Everything degrades to plain text when output isn't a terminal (piped, redirected, CI).
package console

import (
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"
)

// colorsEnabled - Only emit ANSI color codes when writing to a terminal and NO_COLOR (https://no-color.org) isn't set
var colorsEnabled = term.IsTerminal(int(os.Stdout.Fd())) && os.Getenv("NO_COLOR") == ""

var ansiColors = map[string]string{
	"red":     "\033[31m",
	"green":   "\033[32m",
	"yellow":  "\033[33m",
	"blue":    "\033[34m",
	"magenta": "\033[35m",
	"cyan":    "\033[36m",
	"white":   "\033[97m",
	"gray":    "\033[90m",
}

// Color - Wrap text in an ANSI color (see ansiColors). Unknown colors, or output that isn't a terminal, get plain text.
func Color[V any](color string, text V) string {
	asString := fmt.Sprintf("%v", text)
	code, ok := ansiColors[color]
	if !colorsEnabled || !ok {
		return asString
	}
	return code + asString + "\033[0m"
}

// Width - Width of the terminal attached to stdout, or 80 when it isn't a terminal
func Width() int {
	width, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 80
	}
	return width
}

// IsInteractive - True when stdin is a terminal, i.e. someone can answer a prompt
func IsInteractive() bool {
	return term.IsTerminal(int(os.Stdin.Fd()))
}

// PrintRule - Alternating red/green divider, capped at 80 columns
func PrintRule() {
	dashes := min(Width()-5, 80)
	var sb strings.Builder
	for i := range dashes {
		if i%2 == 0 {
			sb.WriteString(Color("red", "-"))
		} else {
			sb.WriteString(Color("green", "-"))
		}
	}
	fmt.Println(sb.String())
}

func PrintIssue(message string) {
	fmt.Println(Color("red", fmt.Sprintf("\n⚠️ %s", message)))
}
