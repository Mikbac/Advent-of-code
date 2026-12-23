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

	fmt.Printf("Answer: %d,%d\n", answer[0], answer[1])
}

func solution(lines []string) []int {
	pointsMap := make(map[string][]int)
	for i := 0; i < len(lines); i++ {
		line := lines[i]

		if shovel, ok := pointsMap["SHOVEL"]; ok {
			return shovel
		}

		if strings.Contains(line, "is at") {
			// A is at 10606,13707
			details := strings.Split(line, " is at ")
			locations := strings.Split(details[1], ",")
			p1, _ := strconv.Atoi(locations[0])
			p2, _ := strconv.Atoi(locations[1])
			pointsMap[details[0]] = []int{p1, p2}
		} else if strings.Contains(line, "from") {
			// B is +17,-161 from A
			details := strings.Split(line, " is ")
			fromLocation := strings.Split(details[1], " from ")
			if location, exists := pointsMap[fromLocation[1]]; exists {
				locations := strings.Split(fromLocation[0], ",")
				p1, _ := strconv.Atoi(locations[0])
				p2, _ := strconv.Atoi(locations[1])
				pointsMap[details[0]] = []int{location[0] + p1, location[1] + p2}
			} else {
				lines = append(lines, line)
			}
		} else if strings.Contains(line, "between") {
			// D is between E and B
			details := strings.Split(line, " is between ")
			betweenLocation := strings.Split(details[1], " and ")
			loc1, exists1 := pointsMap[betweenLocation[0]]
			loc2, exists2 := pointsMap[betweenLocation[1]]
			if exists1 && exists2 {
				newP1 := (loc1[0] + loc2[0]) / 2
				newP2 := (loc1[1] + loc2[1]) / 2
				pointsMap[details[0]] = []int{newP1, newP2}
			} else {
				lines = append(lines, line)
			}
		}

	}

	fmt.Println(pointsMap)

	return pointsMap["SHOVEL"]
}
