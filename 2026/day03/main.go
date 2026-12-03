package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed test.txt
var input string

func findEdgeLengths(mapLine string, startPositionX int) []int {
	edgeLengths := []int{}
	for i := range len(mapLine) - startPositionX {
		if i == 0 {
			continue
		}
		if mapLine[startPositionX] != '#' {
			continue
		}
		if mapLine[startPositionX:][i] == '#' {
			edgeLengths = append(edgeLengths, i)
		}
	}
	return edgeLengths
}

func main() {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	maxX := len(lines) - 1
	maxY := len(lines[0]) - 1

	squares := 0

	for iy := range maxY {
		for ix := range maxX {
			edgeLengths := findEdgeLengths(lines[iy], ix)
			if len(edgeLengths) > 0 {
				for _, edgeLength := range edgeLengths {
					if edgeLength+iy > maxY {
						continue
					}

					if lines[iy+edgeLength][ix] == '#' {
						if lines[iy+edgeLength][ix+edgeLength] == '#' {
							squares += 1
						}
					}
				}
			}
		}
	}

	fmt.Println(squares)
}
