package main

import "fmt"

func twoSum(nums []int, target int) []int {
	seen := make(map[int]int, 0)

	for i, d := range nums {
		seen[d] = i
	}

	for i, d := range nums {
		j, ok := seen[target-d]
		if ok && i != j {
			return []int{i, j}
		}
	}
	return []int{}
}

func main() {
	fmt.Println(twoSum([]int{2, 7, 11, 15}, 9))
	fmt.Println(twoSum([]int{3, 2, 4}, 6))
	fmt.Println(twoSum([]int{3, 3}, 6))
}
