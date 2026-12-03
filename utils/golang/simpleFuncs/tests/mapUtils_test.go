package tests

import (
	"slices"
	"testing"
	"utils/simpleFuncs"
)

func TestSortMapByValuesAndReturnSortedIntKeys(t *testing.T) {
	input := map[int]int{
		1: 10,
		2: 50,
		3: 30,
	}

	got := simpleFuncs.SortMapByValuesAndReturnSortedIntKeys(input)
	want := []int{2, 3, 1}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestSortMapByValuesAndReturnSortedStringKeys(t *testing.T) {
	input := map[string]int{
		"a": 10,
		"b": 50,
		"c": 30,
	}

	got := simpleFuncs.SortMapByValuesAndReturnSortedStringKeys(input)
	want := []string{"b", "c", "a"}

	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
