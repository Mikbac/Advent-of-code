package main

// Created by MikBac on 2026

import (
	"fmt"
	"strings"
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
	totalNumberOfInstructions := 0
	for _, line := range lines {
		length := len(line)
		uniqueChars := getUniqueChars(line)

		if len(uniqueChars) == 0 {
			totalNumberOfInstructions++
			continue
		}

		variations := combinatorics.VariationsStringWithRepetition(uniqueChars, length, []string{})

		shortestVariant := length
		for _, variant := range variations {
			if !isCorrectVariant(variant, line) {
				continue
			}
			shortInstruct := findRepeatingPattern(variant)
			if len(shortInstruct) < shortestVariant && len(shortInstruct) != 0 {
				shortestVariant = len(shortInstruct)
			}
		}
		totalNumberOfInstructions += shortestVariant

	}

	return totalNumberOfInstructions
}

func getUniqueChars(line string) []string {
	available := make(map[rune]bool)
	var result []string

	for _, l := range line {
		if l == '?' {
			continue
		}
		if !available[l] {
			available[l] = true
			result = append(result, string(l))
		}
	}

	return result
}

func isCorrectVariant(variant, line string) bool {
	for p, _ := range variant {
		if string(line[p]) == "?" {
			continue
		} else if string(variant[p]) == string(line[p]) {
			continue
		} else {
			return false
		}
	}
	return true
}

func findRepeatingPattern(variant string) string {
	n := len(variant)
	for length := 1; length <= n; length++ {
		pattern := variant[:length]
		repeats := (n + length - 1) / length

		if strings.Repeat(pattern, repeats)[:n] == variant {
			return pattern
		}
	}

	return ""
}
