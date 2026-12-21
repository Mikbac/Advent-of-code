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
	answer := solution(lines)

	fmt.Println("Answer:", answer)
}

func solution(lines []string) string {
	lightsMap := make(map[string][]string)
	for _, line := range lines {
		lightsAndConn := strings.Split(line, "-")
		vals := strings.Split(lightsAndConn[1], ",")
		lightsMap[lightsAndConn[0]] = append(lightsMap[lightsAndConn[0]], vals...)
		for _, val := range vals {
			lightsMap[val] = append(lightsMap[val], lightsAndConn[0])
		}
	}

	// the shortest distance == the center node
	minDistance := len(lightsMap)
	minNode := ""
	for key, _ := range lightsMap {
		distances := graphs.BfsWithDistances(lightsMap, key)
		numDistances := len(distances)
		if minDistance > numDistances {
			minDistance = numDistances
			minNode = key
		}

	}

	return minNode
}
