package main

// Created by MikBac on 2026

import (
	"fmt"
	"strconv"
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
	ranges := make([][2]int, 0)
	ingredients := make([]int, 0)
	for _, line := range lines {
		if strings.Contains(line, "-") {
			start, _ := strconv.Atoi(strings.Split(line, "-")[0])
			end, _ := strconv.Atoi(strings.Split(line, "-")[1])
			ranges = append(ranges, [2]int{start, end})
		} else if !strings.Contains(line, "-") && len(line) > 0 {
			ingredient, _ := strconv.Atoi(line)
			ingredients = append(ingredients, ingredient)
		}
	}

	finalAnswer := 0
	for _, ingredient := range ingredients {
		for _, r := range ranges {
			if ingredient >= r[0] && ingredient <= r[1] {
				finalAnswer++
				break
			}
		}
	}

	return finalAnswer
}
