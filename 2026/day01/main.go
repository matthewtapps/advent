package main

import (
	_ "embed"
	"fmt"
	"strings"
	"strconv"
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

	mostCommon := []int{0, 0, 0}

	for val, count := range counts {
		if count > counts[mostCommon[0]] {
			mostCommon[2] = mostCommon[1]
			mostCommon[1] = mostCommon[0]
			mostCommon[0] = val
		} else if count > counts[mostCommon[1]] {
			mostCommon[2] = mostCommon[1]
			mostCommon[1] = val
		} else if count > counts[mostCommon[2]] {
			mostCommon[2] = val
		}
	}

	fmt.Printf("%v", mostCommon[0] * mostCommon[1] * mostCommon[2])
}
