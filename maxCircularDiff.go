package main

import "fmt"

func abs(n int) int {
	if n < 0 {
		return -1 * n
	}
	return n
}

func maxAdjacentDistance(nums []int) int {
	max := 0
	for i, n := range nums {
		d := 0
		if i == 0 {
			d = abs(n - nums[len(nums)-1])
		} else {
			d = abs(n - nums[i-1])
		}
		fmt.Println(d)
		if d > max {
			max = d
		}
	}

	return max
}

func main() {
	fmt.Println(maxAdjacentDistance([]int{-2, 1, -5}))
}
