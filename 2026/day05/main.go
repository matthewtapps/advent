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

func main() {
	inputStrings := strings.Split(strings.TrimSpace(input), " ")
	buttons := []Button{}

	for _, button := range inputStrings {
		buttons = append(buttons, parseButton(button))
	}

	results := make(map[int][]Button)

	results[0] = []Button{}
	resultsArray := []int{0}

	for _, firstButton := range buttons {
		currentResult := "0"
		firstPress := firstButton(currentResult)

		firstResult := atoi(firstPress)

		if _, exists := results[firstResult]; !exists {
			results[firstResult] = []Button{firstButton}
			resultsArray = append(resultsArray, firstResult)
		}

		for _, secondButton := range buttons {
			secondPress := secondButton(firstPress)

			secondResult := atoi(secondPress)

			if _, exists := results[secondResult]; !exists {
				results[secondResult] = []Button{secondButton}
				resultsArray = append(resultsArray, secondResult)
			}

			for _, thirdButton := range buttons {
				thirdPress := thirdButton(secondPress)
				fmt.Printf("Secondpress: %v, thirdPress: %v\n", secondPress, thirdPress)

				thirdResult := atoi(thirdPress)

				if _, exists := results[thirdResult]; !exists {
					results[thirdResult] = []Button{thirdButton}
					resultsArray = append(resultsArray, thirdResult)
				}
			}
		}
	}

	sum := 0

	for _, result := range resultsArray {
		sum += result
	}

	fmt.Printf("Sum of all: %v\n", sum)
}
