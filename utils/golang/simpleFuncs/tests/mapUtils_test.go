package tests

import (
	"slices"
	"testing"
	"utils/simpleFuncs"
)

func TestSortMapByValuesAndReturnSortedKeys(t *testing.T) {
	input := map[int]int{
		1: 10,
		2: 50,
		3: 30,
	}

	got := simpleFuncs.SortMapByValuesAndReturnSortedKeys(input)
	want := []int{2, 3, 1}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
