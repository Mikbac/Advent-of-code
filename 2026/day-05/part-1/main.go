package main

// Created by MikBac on 2026

import (
	"fmt"
	"strconv"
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

func solution(lines []string) string {
	buttons := strings.Fields(lines[0])
	reachable := map[string]struct{}{"0": {}}

	for depth := 1; depth <= 3; depth++ {
		sequences := combinatorics.VariationsWithRepetition(buttons, depth, nil)

		for _, sequence := range sequences {
			value := "0"
			for _, button := range sequence {
				value = applyButton(value, button)
			}
			reachable[value] = struct{}{}
		}
	}

	sum := 0
	for value := range reachable {
		number, _ := strconv.Atoi(value)
		sum += number
	}

	return strconv.Itoa(sum)
}

func applyButton(value, button string) string {
	switch {
	case button == "[oct]":
		number, _ := strconv.Atoi(value)
		return strconv.FormatInt(int64(number), 8)

	case button == "[bksp]":
		if len(value) <= 1 {
			return "0"
		}
		return value[:len(value)-1]

	case strings.HasPrefix(button, "[*"):
		factor, _ := strconv.Atoi(button[2 : len(button)-1])
		number, _ := strconv.Atoi(value)
		return strconv.Itoa(number * factor)

	case strings.HasPrefix(button, "[/"):
		divisor, _ := strconv.Atoi(button[2 : len(button)-1])
		number, _ := strconv.Atoi(value)
		return strconv.Itoa(number / divisor)

	case strings.Contains(button, "->"):
		parts := strings.Split(button[1:len(button)-1], "->")
		replaced := strings.ReplaceAll(value, parts[0], parts[1])
		number, _ := strconv.Atoi(replaced)
		return strconv.Itoa(number)

	default:
		appended := button[1 : len(button)-1]
		if value == "0" {
			return appended
		}
		return value + appended
	}
}
