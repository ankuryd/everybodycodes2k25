package util

import (
	"golang.org/x/exp/constraints"
)

// number is a constraint that permits any integer or float type.
type number interface {
	constraints.Integer | constraints.Float
}

func Abs[T number](a T) T {
	if a < 0 {
		return -a
	}

	return a
}

func Mod[T constraints.Integer](a T, b T) T {
	return ((a % b) + b) % b
}
