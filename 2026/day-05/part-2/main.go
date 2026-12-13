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

func solution(lines []string) string {
	buttons := strings.Fields(lines[0])

	reachable := map[string]struct{}{"0": {}}
	queue := []string{"0"}

	for head := 0; head < len(queue); head++ {
		value := queue[head]

		for _, button := range buttons {
			nextValue := applyButton(value, button)

			if len(nextValue) > 4 {
				nextValue = value
			}

			if _, seen := reachable[nextValue]; seen {
				continue
			}

			reachable[nextValue] = struct{}{}
			queue = append(queue, nextValue)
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
