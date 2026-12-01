package main

import (
	_ "embed"
	"fmt"
	"math"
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

func main() {
	lines := strings.Split(strings.TrimSpace(input), "\n")
	counts := map[int]int{}
	for _, line := range lines {
		val := atoi(line)
		counts[val] += 1
	}

	leastCommon := []int{math.MaxInt, math.MaxInt, math.MaxInt}

	for val, count := range counts {
		if leastCommon[0] == math.MaxInt {
			leastCommon[0] = val
		} else if count < counts[leastCommon[0]] {
			leastCommon[2] = leastCommon[1]
			leastCommon[1] = leastCommon[0]
			leastCommon[0] = val
		} else if count < counts[leastCommon[1]] {
			leastCommon[2] = leastCommon[1]
			leastCommon[1] = val
		} else if count < counts[leastCommon[2]] {
			leastCommon[2] = val
		}
	}

	fmt.Printf("%v", leastCommon[0]*leastCommon[1]*leastCommon[2])
}
