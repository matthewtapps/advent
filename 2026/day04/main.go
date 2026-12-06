package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func findMinimumInstructionLength(barcode string) int {
	barcodeLength := len(barcode)

	if barcodeLength == 1 {
		return 1
	}

	for i := range barcodeLength {
		taken := barcode[:i+1]
		check := barcode[i+1:]

		if checkPattern(check, taken) {
			return len(taken)
			
		}
	}
	
	return len(barcode)
}

func checkPattern(barcode string, pattern string) bool {
	currentPattern := []byte(pattern)

	for i := range len(barcode) {
		check := barcode[i]
		expected := currentPattern[i%len(currentPattern)]

		if expected == '?' {
			currentPattern[i%len(currentPattern)] = barcode[i]
			continue
		}

		if check != expected && check != '?' {
			return false
		}
	}

	return true
}

func main() {
	barcode := strings.ReplaceAll(strings.TrimSpace(input), "\n", "")

	minLength := findMinimumInstructionLength(barcode)

	fmt.Printf("%v\n", minLength)
}
