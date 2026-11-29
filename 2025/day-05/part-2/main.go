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

	for _, line := range lines {
		if strings.Contains(line, "-") {
			start, _ := strconv.Atoi(strings.Split(line, "-")[0])
			end, _ := strconv.Atoi(strings.Split(line, "-")[1])
			ranges = append(ranges, [2]int{start, end})
		}
	}

	mergedRanges := make([][2]int, 0)

	for true {
		oldMergedRanges := mergedRanges
		mergedRanges = getMergedRanges(ranges)
		if len(oldMergedRanges) == len(mergedRanges) {
			break
		}
		ranges = mergedRanges
	}

	rangesSum := 0
	for _, r := range mergedRanges {
		rangesSum += r[1] - r[0] + 1
	}

	return rangesSum
}

func getMergedRanges(ranges [][2]int) [][2]int {
	mergedRanges := make([][2]int, 0)

	for _, r := range ranges {
		if len(mergedRanges) == 0 {
			mergedRanges = append(mergedRanges, r)
			continue
		}

		guardian := true
		for i, mr := range mergedRanges {
			if r[0] <= mr[1] && r[1] >= mr[0] {
				mr[0] = min(mr[0], r[0])
				mr[1] = max(mr[1], r[1])
				mergedRanges[i] = mr
				guardian = false
				break
			}
		}

		if guardian {
			mergedRanges = append(mergedRanges, r)
		}

	}

	return mergedRanges
}
