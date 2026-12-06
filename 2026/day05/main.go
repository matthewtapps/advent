package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func atoi(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

type Button func(s string) string

func parseButton(input string) Button {
	button := strings.Trim(input, "[]")
	switch {
	case strings.HasPrefix(button, "*"):
		digit := atoi(button[1:])
		return func(s string) string { return strconv.Itoa(atoi(s) * digit) }
	case strings.HasPrefix(button, "/"):
		digit := atoi(button[1:])
		return func(s string) string { return strconv.Itoa(atoi(s) / digit) }
	case strings.Contains(button, "->"):
		return func(s string) string { return strings.ReplaceAll(s, string(button[0]), string(button[3])) }
	case button == "oct":
		return func(s string) string { return strconv.FormatInt(int64(atoi(s)), 8) }
	case button == "bksp":
		return func(s string) string {
			if len(s) > 1 {
				return s[:max(len(s)-1, 0)]
			} else {
				return "0"
			}
		}
	default:
		return func(s string) string {
			if s == "0" {
				return button
			} else {
				return s + button
			}
		}
	}
}

func discoverEveryButtonCombinationResult(buttons []Button) []int {
	seen := make(map[int]bool)

	seen[0] = true

	return discoverEveryButtonCombinationResultRecursive("0", buttons, seen)
}

func discoverEveryButtonCombinationResultRecursive(currentInput string, buttons []Button, seen map[int]bool) []int {
	results := []int{}
	for _, button := range buttons {
		press := button(currentInput)
		if seen[atoi(press)] {
			continue
		}
		if len(press) > 4 {
			continue
		}
		seen[atoi(press)] = true
		results = append(results, atoi(press))
		results = append(results, discoverEveryButtonCombinationResultRecursive(press, buttons, seen)...)
	}
	return results
}

func main() {
	inputStrings := strings.Split(strings.TrimSpace(input), " ")
	buttons := []Button{}

	for _, button := range inputStrings {
		buttons = append(buttons, parseButton(button))
	}

	results := discoverEveryButtonCombinationResult(buttons)

	sum := 0

	for _, result := range results {
		sum += result
	}

	fmt.Printf("Sum of all: %v\n", sum)
}
