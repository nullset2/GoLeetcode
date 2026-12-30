package main

import (
	"fmt"
)

func leastBricks(wall [][]int) int {
	lengths := make([][]int, 0)

	for _, n := range wall {
		cumulative := 0
		length := []int{}
		for _, b := range n {
			cumulative += b
			length = append(length, cumulative)
		}
		lengths = append(lengths, length)
	}

	maxCount := -1
	merged := []int{}

	for _, r := range lengths {
		merged = append(merged, r[:len(r)-1]...)
	}

	count := make(map[int]int, 0)
	for _, x := range merged {
		count[x]++
	}

	if len(count) == 0 {
		return len(wall)
	}

	for _, v := range count {
		if v > maxCount {
			maxCount = v
		}
	}

	return len(wall) - maxCount
}

func main() {
	fmt.Println(leastBricks([][]int{[]int{1, 2, 2, 1}, []int{3, 1, 2}, []int{1, 3, 2}, []int{2, 4}, []int{3, 1, 2}, []int{1, 3, 1, 1}}))
	fmt.Println(leastBricks([][]int{[]int{1}, []int{1}, []int{1}}))
}
