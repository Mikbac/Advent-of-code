package main

// Created by MikBac on 2026

import (
	"fmt"
	"strings"
	"utils/lineReader"
)

func main() {
	//lines := lineReader.ReadStringsFromFile("sample")
	lines := lineReader.ReadStringsFromFile("input")
	answer := solution(lines)

	fmt.Println("Answer:", answer)
}

func solution(lines []string) int {

	currentChar := "r"
	jumpsSum := 0

	for _, char := range lines[0] {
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
