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
	numbersList := make([][]int, 0)
	operations := make([]string, 0)
	for _, line := range lines {
		if !strings.Contains(line, "+") {
			parts := strings.Fields(line)
			var numbersFromLine []int
			for _, part := range parts {
				num, _ := strconv.Atoi(part)
				numbersFromLine = append(numbersFromLine, num)
			}
			numbersList = append(numbersList, numbersFromLine)
		} else {
			operations = append(operations, strings.Fields(line)...)
		}
	}

	finalResult := 0

	for i := 0; i < len(operations); i += 1 {
		result := numbersList[0][i]
		for _, number := range numbersList[1:] {
			if operations[i] == "+" {
				result += number[i]
			} else if operations[i] == "*" {
				result *= number[i]
			}
		}

		finalResult += result

	}

	return finalResult
}
