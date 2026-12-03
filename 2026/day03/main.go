package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

// An offset from one corner to the next corner
type Vector struct {
	x_offset int
	y_offset int
}

type Coord struct {
	x int
	y int
}

func isTree(treeMap []string, coord Coord) bool {
	maxY := len(treeMap)
	maxX := len(treeMap[0])

	x, y := coord.x, coord.y

	if y >= 0 && y < maxY {
		if x >= 0 && x < maxX && treeMap[y][x] == '#' {
			return true
		}
	}

	return false
}

func findSquares(treeMap []string, coord Coord) int {
	if !isTree(treeMap, coord) {
		return 0
	}

	squares := 0

	potentialSquareVectors := findFirstCornerVectors(treeMap, coord)

	for _, vector := range potentialSquareVectors {
		// We know that corner 2 is a tree already
		secondCornerY := coord.y + vector.y_offset
		secondCornerX := coord.x + vector.x_offset

		thirdCornerY := secondCornerY + vector.x_offset
		thirdCornerX := secondCornerX - vector.y_offset

		if !isTree(treeMap, Coord{thirdCornerX, thirdCornerY}) {
			continue
		}

		fourthCornerY := thirdCornerY - vector.y_offset
		fourthCornerX := thirdCornerX - vector.x_offset

		if isTree(treeMap, Coord{fourthCornerX, fourthCornerY}) {
			squares += 1
		}
	}

	return squares
}

func findFirstCornerVectors(treeMap []string, coord Coord) []Vector {
	maxY := len(treeMap)
	maxX := len(treeMap[0])
	firstCornerVectors := []Vector{}
	for iy := range maxY - coord.y {
		yCoord := iy + coord.y
		for ix := range maxX - coord.x {
			xCoord := ix + coord.x
			if xCoord == coord.x {
				continue
			}

			if isTree(treeMap, Coord{xCoord, yCoord}) {
				firstCornerVectors = append(firstCornerVectors, Vector{x_offset: ix, y_offset: iy})
			}
		}
	}

	return firstCornerVectors
}

func main() {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	maxY := len(lines)
	maxX := len(lines[0])

	squares := 0

	for iy := range maxY {
		for ix := range maxX {
			squares += findSquares(lines, Coord{ix, iy})
		}
	}

	fmt.Println(squares)
}
