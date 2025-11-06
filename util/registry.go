package util

import (
	"sort"
)

type Solve func(bool)

var registry = make(map[int]Solve)

func Register(day int, solution Solve) {
	registry[day] = solution
}

func GetAllDays() map[int]Solve {
	return registry
}

func GetSortedDays() []int {
	days := make([]int, 0, len(registry))
	for day := range registry {
		days = append(days, day)
	}
	sort.Ints(days)
	return days
}
