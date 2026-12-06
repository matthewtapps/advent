package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func uniqueInstructions(barcode string) []rune {
	seen := make(map[rune]struct{})
	result := []rune{}

	for _, instruction := range barcode {
		if instruction == '?' {
			continue
		}
		if _, exists := seen[instruction]; !exists {
			seen[instruction] = struct{}{}
			result = append(result, instruction)
		}
	}
	if len(result) == 0 {
		return []rune{'b'}
	}
	return result
}

func findMinimumInstructionLength(barcode string) int {
	barcodeLength := len(barcode)
	instructionLengths := []int{barcodeLength}

	if barcodeLength == 1 {
		return 1
	}

	candidateInstructions := uniqueInstructions(barcode)

	for i := range barcodeLength {
		taken := barcode[:i+1]
		check := barcode[i+1:]

		candidateTakens := generateCandidatePatterns(taken, candidateInstructions)
		candidateChecks := generateCandidatePatterns(check, candidateInstructions)

		for _, candidateTaken := range candidateTakens {
			for _, candidateCheck := range candidateChecks {
				if checkPattern(candidateCheck, candidateTaken) {
					instructionLengths = append(instructionLengths, len(candidateTaken))
				}
			}
		}
	}

	return slices.Min(instructionLengths)
}

func generateCandidatePatterns(pattern string, candidateInstructions []rune) []string {
	if !strings.Contains(pattern, "?") {
		return []string{pattern}
	}

	candidatePatterns := []string{}

	remainingPattern := pattern[1:]

	remainingCandidates := generateCandidatePatterns(remainingPattern, candidateInstructions)

	for _, candidate := range remainingCandidates {
		if pattern[0] == '?' {
			for _, candidateInstruction := range candidateInstructions {
				candidatePatterns = slices.Concat(candidatePatterns, []string{string(candidateInstruction) + candidate})
			}
		} else {
			candidatePatterns = slices.Concat(candidatePatterns, []string{string(pattern[0]) + candidate})
		}
	}

	return candidatePatterns
}

func checkPattern(checkBarcode string, pattern string) bool {
	patternLength := len(pattern)
	remainingBarcode := checkBarcode

	for len(remainingBarcode) > patternLength {
		take := remainingBarcode[:patternLength]
		remainingBarcode = remainingBarcode[patternLength:]
		if take != pattern {
			return false
		}
	}

	for i, instruction := range remainingBarcode {
		if instruction != rune(pattern[i]) {
			return false
		}
	}

	return true
}

func main() {
	lines := strings.Split(strings.TrimSpace(input), "\n")

	totalInstructions := 0

	for _, barcode := range lines {
		minLength := findMinimumInstructionLength(barcode)
		totalInstructions += minLength
	}

	fmt.Printf("%v\n", totalInstructions)
}
