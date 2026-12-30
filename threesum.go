package main

import (
	"fmt"
	"sort"
)

func threeSum(nums []int) [][]int {
	result := make([][]int, 0)
	seen := make(map[string]bool, 0)

	for i, _ := range nums {
		for j, _ := range nums {
			if i == j {
				continue
			}

			for k, _ := range nums {
				if i == j || i == k || j == k {
					continue
				}
				if nums[i]+nums[j]+nums[k] == 0 {
					triplet := []int{nums[i], nums[j], nums[k]}
					sort.Ints(triplet)
					key := fmt.Sprintf("%d,%d,%d", triplet[0], triplet[1], triplet[2])

					if !seen[key] {
						seen[key] = true
						result = append(result, []int{nums[i], nums[j], nums[k]})
					}
				}

			}
		}
	}
	return result
}

func main() {
	fmt.Println(fmt.Println(threeSum([]int{-1, 0, 1, 2, -1, -4})))
}
