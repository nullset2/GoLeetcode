package main

import "fmt"

func searchRange(nums []int, target int) []int {
	if len(nums) == 0 {
		return []int{-1, -1}
	}
	l := 0
	r := len(nums) - 1
	for l <= r {
		m := (l + r) / 2
		if nums[m] == target {
			max := m
			min := m
			for i := m; i >= 0 && nums[i] == nums[m]; i-- {
				min = i
			}
			for i := m; i < len(nums) && nums[i] == nums[m]; i++ {
				max = i
			}
			return []int{min, max}
		} else if nums[m] > target {
			r = m - 1
		} else {
			l = m + 1
		}
	}

	return []int{-1, -1}
}

func main() {
	fmt.Println(searchRange([]int{5, 7, 7, 8, 8, 10}, 8))
}
