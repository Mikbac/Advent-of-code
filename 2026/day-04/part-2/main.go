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
	line := ""
	for _, l := range lines {
		line += l
	}

	length := len(line)

	for instructions := 1; instructions <= length; instructions++ {
		valid := true

		for residue := 0; residue < instructions && valid; residue++ {
			expected := ""

			for position := residue; position < length; position += instructions {
				color := string(line[position])
				if color == "?" {
					continue
				}

				if expected == "" {
					expected = color
				} else if color != expected {
					valid = false
					break
				}
			}
		}

		if valid {
			return instructions
		}
	}

	return 0
}
