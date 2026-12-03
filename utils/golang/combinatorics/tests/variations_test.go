package tests

import (
	"testing"
	"utils/combinatorics"
)

func TestVariationsWithRepetition(t *testing.T) {
	values := combinatorics.VariationsWithRepetition([]string{"a", "b"}, 3, []string{})
	// [[a a a] [a a b] [a b a] [a b b] [b a a] [b a b] [b b a] [b b b]]

	if len(values) != 8 {
		t.Errorf("Expected 8 elements, but got \"%v\"", len(values))
	}
}

func TestVariationsStringWithRepetition(t *testing.T) {
	values := combinatorics.VariationsStringWithRepetition([]string{"a", "b"}, 3, []string{})
	// [aaa aab aba abb baa bab bba bbb]

	if len(values) != 8 {
		t.Errorf("Expected 8 elements, but got \"%v\"", len(values))
	}
}

func TestVariationsStringWithoutRepetition(t *testing.T) {
	values := combinatorics.VariationsStringWithoutRepetition([]string{"a", "b", "c"}, 2)
	// [ab ac ba bc ca cb]

	if len(values) != 6 {
		t.Errorf("Expected 6 elements, but got \"%v\"", len(values))
	}
}
