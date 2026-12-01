package registry

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

type Day struct {
	Year  int
	Day   int
	Part1 Part
	Part2 Part
}

// Part - A part's solver paired with the answer it expects for the committed input. Build one with Expect.
type Part struct {
	solve func(input string) (answer any, correct bool)
	want  any
}

// Expect - Pair a part's solver with its expected answer, example: registry.Expect(day1part1, 3)
func Expect[T comparable](solve func(input string) T, want T) Part {
	return Part{
		solve: func(input string) (any, bool) {
			answer := solve(input)
			return answer, answer == want
		},
		want: want,
	}
}

type Result struct {
	Solved   bool
	Answer   any
	Want     any
	Correct  bool
	Err      error
	Duration time.Duration
}

type SolutionRegistry map[int]map[int]Day

var Registry = make(SolutionRegistry)

// Register - Add a day's solutions. Call it from the day file's init().
func Register(d Day) {
	if Registry[d.Year] == nil {
		Registry[d.Year] = make(map[int]Day)
	}
	if _, exists := Registry[d.Year][d.Day]; exists {
		panic(fmt.Sprintf("%d day %d is registered twice", d.Year, d.Day))
	}
	Registry[d.Year][d.Day] = d
}

// Years - All years with at least one registered solution, sorted ascending.
func (r SolutionRegistry) Years() []int {
	return slices.Sorted(maps.Keys(r))
}

// Days - All registered days for a year, sorted ascending.
func (r SolutionRegistry) Days(year int) []int {
	return slices.Sorted(maps.Keys(r[year]))
}

func (r SolutionRegistry) Run(year int, day int) ([2]Result, error) {
	d, ok := r[year][day]
	if !ok {
		return [2]Result{}, fmt.Errorf("no solution registered for %d day %d", year, day)
	}
	return [2]Result{
		runPart(d.Part1, year, day, 1),
		runPart(d.Part2, year, day, 2),
	}, nil
}

func runPart(p Part, year int, day int, part int) (result Result) {
	if p.solve == nil {
		return Result{}
	}
	result = Result{Solved: true, Want: p.want}

	input, err := readInput(year, day, part)
	if err != nil {
		result.Err = err
		return result
	}

	start := time.Now()
	defer func() {
		result.Duration = time.Since(start)
		if recovered := recover(); recovered != nil {
			result.Err = fmt.Errorf("panic: %v", recovered)
		}
	}()
	result.Answer, result.Correct = p.solve(input)
	return result
}

// repoRoot - The folder holding the shared inputs/ directory (the repo root), found by walking up from the
// working directory. Lets the runner work from go/ or any other folder inside the repo.
var repoRoot = sync.OnceValues(func() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, "inputs")); err == nil && info.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("could not find an inputs/ folder in this directory or any parent")
		}
		dir = parent
	}
})

// readInput - Inputs are shared by every language at <repo>/inputs/YYYY/DD.txt. Part 2 uses
// inputs/YYYY/DD.p2.txt when it exists (for puzzles whose part 2 example differs), otherwise it shares part 1's.
func readInput(year int, day int, part int) (string, error) {
	root, err := repoRoot()
	if err != nil {
		return "", err
	}
	path := fmt.Sprintf("inputs/%d/%02d.txt", year, day) // relative to root, which keeps error messages short
	if part == 2 {
		p2 := fmt.Sprintf("inputs/%d/%02d.p2.txt", year, day)
		if _, err := os.Stat(filepath.Join(root, p2)); err == nil {
			path = p2
		}
	}
	b, err := os.ReadFile(filepath.Join(root, path))
	if errors.Is(err, os.ErrNotExist) {
		return "", fmt.Errorf("missing input file %s", path)
	}
	if err != nil {
		return "", fmt.Errorf("could not read input file %s: %w", path, err)
	}
	return string(b), nil
}
