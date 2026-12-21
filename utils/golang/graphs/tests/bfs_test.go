package tests

import (
	"reflect"
	"testing"
	"utils/graphs"
)

func TestBfsWithDistances(t *testing.T) {
	graph := map[string][]string{
		"A": {"B", "C"},
		"B": {"A", "D", "E"},
		"C": {"A", "F"},
		"D": {"B"},
		"E": {"B", "F"},
		"F": {"C", "E", "G"},
		"G": {"F"},
	}

	got := graphs.BfsWithDistances(graph, "A")
	want := map[int][]string{
		0: {"A"},
		1: {"B", "C"},
		2: {"D", "E", "F"},
		3: {"G"},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}
