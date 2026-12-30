package main

import (
	"fmt"
	"math"
)

func closestTarget(words []string, target string, startIndex int) int {
	n := len(words)
	min := math.MaxInt
	i := startIndex
	for x := 0; ; x++ {
		if words[i] == target {
			if x < min {
				min = x
			}
			break
		}

		i = (i + 1) % n
		if i == startIndex {
			break
		}
	}

	i = startIndex

	for x := 0; ; x++ {
		if words[i] == target {
			if x < min {
				min = x
			}
			break
		}

		i = (i - 1 + n) % n
		if i == startIndex {
			break
		}
	}
	if min == math.MaxInt {
		return -1
	}

	return min
}

func main() {
	fmt.Println(closestTarget([]string{"i", "eat", "leetcode"}, "ate", 0))
}
