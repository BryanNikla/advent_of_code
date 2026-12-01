package registry

import (
	"fmt"
	"maps"
	"slices"

	"advent_of_code/utils"
)

type SolutionRegistry map[int]map[int]func() utils.Solution

var Registry = make(SolutionRegistry)

func RegisterSolution(year int, day int, solution func() utils.Solution) {
	if _, exists := Registry[year]; !exists {
		Registry[year] = make(map[int]func() utils.Solution)
	}
	Registry[year][day] = solution
}

// Years - All years with at least one registered solution, sorted ascending.
func (r SolutionRegistry) Years() []int {
	return slices.Sorted(maps.Keys(r))
}

// Days - All registered days for a year, sorted ascending.
func (r SolutionRegistry) Days(year int) []int {
	return slices.Sorted(maps.Keys(r[year]))
}

func (r SolutionRegistry) Run(year int, day int) (solution utils.Solution, err error) {
	solver, ok := r[year][day]
	if !ok {
		return utils.Solution{}, fmt.Errorf("no solution registered for %d day %d", year, day)
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%v", recovered)
		}
	}()
	return solver(), nil
}
