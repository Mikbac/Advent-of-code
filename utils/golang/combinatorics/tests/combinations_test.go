package tests

import (
	"reflect"
	"testing"
	"utils/combinatorics"
)

func TestCombinations(t *testing.T) {
	values := combinatorics.Combinations([]string{"a", "b", "c"}, 2)
	want := [][]string{{"a", "b"}, {"a", "c"}, {"b", "c"}}

	if !reflect.DeepEqual(values, want) {
		t.Errorf("Expected %v, but got %v", want, values)
	}
}
