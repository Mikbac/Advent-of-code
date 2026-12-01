package simpleFuncs

import (
	"cmp"
	"slices"
)

func SortMapByValuesAndReturnSortedKeys(intIntMap map[int]int) []int {
	values := make([]int, 0, len(intIntMap))
	for val := range intIntMap {
		values = append(values, val)
	}

	slices.SortFunc(values, func(a, b int) int {
		return cmp.Compare(intIntMap[b], intIntMap[a])
	})

	return values
}
