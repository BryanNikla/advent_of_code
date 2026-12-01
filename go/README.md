# Go

## To Run Code

Execute code using Go from this directory:

`go run .`

When run in a terminal, the program prompts for any year/day not passed as a flag.
Year defaults to the latest AoC event, day defaults to all days.

#### Examples:

`go run .`

`go run . -year 2025`

`go run . -year 2025 -day 5`

#### Output

One row per day with each part's answer and the time spent, then a summary:

```
Day  1   ✅ 3                   ✅ 6                        2µs
Day 12   ❌ 1                      —                        5µs
         └ Part 1: got 1, want 2
```

The program exits with status 1 if any part fails, so it can be used as a quick check.

## Inputs

Inputs are shared with the other languages in the repo's top level `inputs/` directory, as `inputs/YYYY/DD.txt`.
Part 2 shares that file unless `inputs/YYYY/DD.p2.txt` exists, for puzzles whose part 2 example differs.
The runner finds `inputs/` by searching upward from the current directory, so it can be run from anywhere in the repo.

## Adding a Day

Create `solutions/yearYYYY/dayN.go`, put the example in `inputs/YYYY/DD.txt` at the repo root, and register each part with its expected answer from `init()`:

```go
func init() {
	registry.Register(registry.Day{
		Year: 2026, Day: 2,
		Part1: registry.Expect(day2part1, 123),
		Part2: registry.Expect(day2part2, 456),
	})
}
```

Leave a part out until it's solved. A new year also needs its package imported in `main.go`.

## Layout

| Path | What |
|---|---|
| `main.go` | Flags, prompts, and the year package imports |
| `internal/runner` | Runs solutions and prints the results table |
| `internal/console` | Colors, terminal width, and the holiday divider |
| `registry` | `Register`/`Expect`, input loading, and running each part |
| `solutions/yearYYYY` | One file per day |
| `utils` | Shared puzzle helpers (grids, ranges, math, DSU, ...) |
