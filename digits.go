package main

import (
	"fmt"
	"sort"
	"strconv"
)

func findEvenNumbers(digits []int) []int {
	evens := make(map[int]int, 0)
	for i, d1 := range digits {
		for j, d2 := range digits {
			if j == i {
				continue
			}
			for k, d3 := range digits {
				if k == i || k == j || d1 == 0 {
					continue
				}

				c, _ := strconv.Atoi(strconv.Itoa(d1) + strconv.Itoa(d2) + strconv.Itoa(d3))
				if c%2 == 0 {
					evens[c] = 1
				}
			}
		}
	}
	filtered := make([]int, 0)
	for k, _ := range evens {
		filtered = append(filtered, k)
	}
	sort.Ints(filtered)
	return filtered
}

func main() {
	fmt.Println(findEvenNumbers([]int{1, 2, 3}))
	fmt.Println(findEvenNumbers([]int{2, 1, 3, 0}))
	fmt.Println(findEvenNumbers([]int{2, 2, 8, 8, 2}))
}
