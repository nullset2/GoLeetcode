package main

import "fmt"

func merge(intervals [][]int) [][]int {
	result := make([][]int, 0)
	used := make([]bool, len(intervals))
	for i, i1 := range intervals {
		if used[i] {
			continue
		}
		used[i] = true
		maxEnd := -99999
		tmp := 0
		for j, i2 := range intervals {
			if i1[1] >= i2[0] {
				if i2[1] > maxEnd {
					maxEnd = i2[1]
					tmp = j
				}
			}
		}

		used[tmp] = true
		n := []int{i1[0], maxEnd}
		result = append(result, n)
	}

	return result
}

func main() {
	fmt.Println(merge([][]int{{1, 3}, {2, 6}, {8, 10}, {15, 18}}))
	fmt.Println(merge([][]int{{1, 4}, {4, 5}}))
}
