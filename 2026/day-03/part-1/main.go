package main

// Created by MikBac on 2026

import (
	"fmt"
	"slices"
	"utils/combinatorics"
	"utils/lineReader"
)

func main() {
	//lines := lineReader.ReadStringsFromFile("sample")
	lines := lineReader.ReadStringsFromFile("input")
	answer := solution(lines)

	fmt.Println("Answer:", answer)
}

func solution(lines []string) int {
	points := [][]int{}

	for p1, line := range lines {
		for p2, p := range line {
			if string(p) == "#" {
				points = append(points, []int{p1, p2})
			}
		}
	}

	// [0 0] [0 1] ...
	combinations := combinatorics.Combinations(points, 2)

	squaresSum := 0
	for _, pair := range combinations {
		p1, p2 := pair[0], pair[1]
		x1, y1 := p1[0], p1[1]
		x2, y2 := p2[0], p2[1]

		if x1 < x2 && y1 < y2 {
			dx := x2 - x1
			dy := y2 - y1

			if dx == dy {
				p3 := [2]int{x1, y2}
				p4 := [2]int{x2, y1}

				if containsPoint(points, p3) && containsPoint(points, p4) {
					squaresSum++
				}
			}
		}
	}

	return squaresSum
}

func containsPoint(points [][]int, target [2]int) bool {
	return slices.ContainsFunc(points, func(p []int) bool {
		return p[0] == target[0] && p[1] == target[1]
	})
}
