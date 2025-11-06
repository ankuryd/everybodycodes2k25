package util

import (
	"fmt"
	"log"
	"strconv"
)

func ConvertToInt(input string) int {
	num, err := strconv.Atoi(input)
	if err != nil {
		log.Fatalf("Error converting to int: %v", err)
	}

	return num
}

func ConvertToInts(input []string) ([]int, error) {
	result := make([]int, len(input))

	for i, v := range input {
		num, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("error converting to int: %w", err)
		}

		result[i] = num
	}

	return result, nil
}
