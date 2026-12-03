package simpleFuncs

import (
	"cmp"
	"slices"
)

func SortMapByValuesAndReturnSortedIntKeys(intIntMap map[int]int) []int {
	values := make([]int, 0, len(intIntMap))
	for val := range intIntMap {
		values = append(values, val)
	}

	slices.SortFunc(values, func(a, b int) int {
		return cmp.Compare(intIntMap[b], intIntMap[a])
	})

	return values
}

func SortMapByValuesAndReturnSortedStringKeys(stringIntMap map[string]int) []string {
	values := make([]string, 0, len(stringIntMap))
	for val := range stringIntMap {
		values = append(values, val)
	}

	slices.SortFunc(values, func(a, b string) int {
		return cmp.Compare(stringIntMap[b], stringIntMap[a])
	})

	return values
}
