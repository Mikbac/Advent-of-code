package tests

import (
	"testing"
	"utils/geometric"
)

func TestIsAxisOrRotatedSquareOnAxisSquare(t *testing.T) {
	isSquare := geometric.IsAxisSquare([2]int{0, 0}, [2]int{0, 1}, [2]int{1, 0}, [2]int{1, 1})

	if !isSquare {
		t.Errorf("Expected true, but got %v", isSquare)
	}
}

func TestIsAxisOrRotatedSquareOnRotatedSquare(t *testing.T) {
	isSquare := geometric.IsAxisOrRotatedSquare([2]int{0, 4}, [2]int{2, 0}, [2]int{4, 6}, [2]int{6, 2})

	if !isSquare {
		t.Errorf("Expected true, but got %v", isSquare)
	}
}
