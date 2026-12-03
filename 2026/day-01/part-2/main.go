package main

// Created by MikBac on 2026

import (
	"fmt"
	"utils/lineReader"
	"utils/simpleFuncs"
)

func main() {
	//lines := lineReader.ReadStringsFromFile("sample")
	lines := lineReader.ReadIntsFromFile("input")
	answer := solution(lines)

	fmt.Println("Answer:", answer)
}

func solution(lines []int) int {
	numberCounter := make(map[int]int)
	for _, line := range lines {
		numberCounter[line] = numberCounter[line] + 1
	}

	values := simpleFuncs.SortMapByValuesAndReturnSortedIntKeys(numberCounter)

	return values[len(values)-1] * values[len(values)-2] * values[len(values)-3]
}
