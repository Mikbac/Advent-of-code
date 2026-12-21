package main

// Created by MikBac on 2026

import (
	"fmt"
	"strings"
	"utils/graphs"
	"utils/lineReader"
)

func main() {
	//lines := lineReader.ReadStringsFromFile("sample")
	lines := lineReader.ReadStringsFromFile("input")
	answer1, answer2 := solution(lines)

	fmt.Println("Answer:", answer1, answer2)
}

func solution(lines []string) (int, int) {
	lightsMap := make(map[string][]string)
	for _, line := range lines {
		lightsAndConn := strings.Split(line, "-")
		vals := strings.Split(lightsAndConn[1], ",")
		lightsMap[lightsAndConn[0]] = append(lightsMap[lightsAndConn[0]], vals...)
		for _, val := range vals {
			lightsMap[val] = append(lightsMap[val], lightsAndConn[0])
		}
	}

	distances1 := graphs.BfsWithDistances(lightsMap, "1")
	distances2 := graphs.BfsWithDistances(lightsMap, "2")
	distances3 := graphs.BfsWithDistances(lightsMap, "3")
	distances2026 := graphs.BfsWithDistances(lightsMap, "2026")

	x1, y1 := 47, 30
	distanceX2, distanceY2 := 29-x1, 59-y1
	distanceX3, distanceY3 := 56-x1, 35-y1

	left, right := "", ""
	for id, neighbors := range lightsMap {
		if len(neighbors) != 2 {
			continue
		}

		base := getDistance(distances1, id)
		change2 := getDistance(distances2, id) - base
		change3 := getDistance(distances3, id) - base

		if change2 == distanceX2+distanceY2 && change3 == distanceX3+distanceY3 {
			left = id
			continue
		}

		if change2 == distanceY2-distanceX2 && change3 == distanceY3-distanceX3 {
			right = id
		}
	}

	a := getDistance(distances2026, left) - getDistance(distances1, left)
	b := getDistance(distances2026, right) - getDistance(distances1, right)

	dx, dy := (a-b)/2, (a+b)/2
	return x1 + dx, y1 + dy
}

func getDistance(layers map[int][]string, cornerID string) int {
	for steps, ids := range layers {
		for _, id := range ids {
			if id == cornerID {
				return steps
			}
		}
	}
	return 0
}
