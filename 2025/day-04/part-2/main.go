package main

// Created by MikBac on 2026

import (
	"fmt"
	"utils/lineReader"
)

func main() {
	//lines := lineReader.ReadStringsFromFile("sample")
	lines := lineReader.ReadStringsFromFile("input")
	answer := solution(lines)

	fmt.Println("Answer:", answer)
}

func solution(lines []string) int {
	finalResult := 0
	guardian := true

	for guardian {
		guardian = false
		newLines := make([]string, len(lines))

		for linePos, line := range lines {
			for colPos, _ := range line {
				if string(lines[linePos][colPos]) == "@" {
					positionsToCheck := [][2]int{
						{linePos - 1, colPos - 1},
						{linePos - 1, colPos},
						{linePos - 1, colPos + 1},
						{linePos, colPos - 1},
						{linePos, colPos + 1},
						{linePos + 1, colPos - 1},
						{linePos + 1, colPos},
						{linePos + 1, colPos + 1},
					}

					counter := 0
					for _, pos := range positionsToCheck {
						if pos[0] >= 0 && pos[0] < len(lines) && pos[1] >= 0 && pos[1] < len(lines[pos[0]]) {
							if string(lines[pos[0]][pos[1]]) == "@" {
								counter++
							}
						}
					}

					if counter < 4 {
						finalResult++
						guardian = true
						newLines[linePos] = newLines[linePos] + "."
					} else {
						newLines[linePos] = newLines[linePos] + "@"
					}
				} else {
					newLines[linePos] = newLines[linePos] + string(lines[linePos][colPos])
				}
			}
		}
		copy(lines, newLines)
	}

	return finalResult
}
