package main

import (
	_ "embed"
	"fmt"
)

//go:embed input.txt
var input string

func waypointToInt(character byte) int {
	switch character {
	case 'r':
		return 1
	case 'o':
		return 2
	case 'y':
		return 3
	case 'g':
		return 4
	case 'b':
		return 5
	}
	return 6
}

func findDistance(current int, instruction int) int {
	if current == instruction {
		return 6
	}

	if current < instruction {
		return instruction - current
	}

	return 6 - (current - instruction)
}

func findMaxDistance(remainingInstructions string, current int) (string, int, int) {
	maxDistance := 0
	maxDistanceIndex := 0
	remainingInstructionsLength := len(remainingInstructions)

	for i := range remainingInstructionsLength - 1 {
		instruction := waypointToInt(remainingInstructions[i])

		distance := findDistance(current, instruction)

		if distance > maxDistance {
			maxDistance = distance
			maxDistanceIndex = i
		}
	}

	instruction := waypointToInt(remainingInstructions[maxDistanceIndex])

	before, after := remainingInstructions[:maxDistanceIndex], remainingInstructions[maxDistanceIndex+1:]

	return before + after, maxDistance, instruction
}

func main() {
	totalDistance := 0
	current := 1
	inputLen := len(input)
	remaining := input
	for range inputLen - 1 {
		newRemaining, distance, instruction := findMaxDistance(remaining, current)
		totalDistance += distance
		current = instruction
		remaining = newRemaining
	}
	fmt.Printf("%v\n", totalDistance)
}
