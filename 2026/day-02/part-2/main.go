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

// rrbbyy
// r -6-> r -6-> r -4-> b -6-> b -4-> y -6-> y
// 32
func solution(lines []string) int {
	elements := make(map[string]int)
	elements["r"] += 1

	for _, char := range lines[0] {
		elements[string(char)] += 1
	}

	finalAns := 0
	keys := []string{}
	for key, numb := range elements {
		finalAns += (numb - 1) * 6
		keys = append(keys, key)
	}

	optimalDistanceOrder := 0
	for _, c := range combinatorics.VariationsStringWithoutRepetition(keys, len(keys)) {
		distance := calcDistances(c)
		if distance > optimalDistanceOrder {
			optimalDistanceOrder = distance
		}
	}

	return finalAns + optimalDistanceOrder
}

func calcDistances(line string) int {

	if string(line[0]) != "r" {
		return 0
	}

	currentChar := "r"
	jumpsSum := 0

	for _, char := range line[1:] {
		res := calcDistance(currentChar, string(char))
		currentChar = string(char)
		jumpsSum += res
	}

	return jumpsSum
}

func calcDistance(char1 string, char2 string) int {
	template := "roygbv"

	start := strings.IndexAny(template, char1)
	end := strings.LastIndexAny(template, char2)

	ans := end - start
	if ans == 0 {
		return len(template)
	} else if ans < 0 {
		return ans + len(template)
	} else {
		return ans
	}
}
