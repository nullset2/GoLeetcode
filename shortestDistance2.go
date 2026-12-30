package main

import (
	"fmt"
	"math"
)

func closestTarget(nums []int, target int, startIndex int) int {
	n := len(nums)
	min := math.MaxInt
	i := startIndex
	for x := 1; ; x++ {
		i = (i + 1) % n
		if i == startIndex {
			break
		}
		if nums[i] == target {
			if x < min {
				min = x
			}
			break
		}
	}

	i = startIndex

	for x := 1; ; x++ {
		i = (i - 1 + n) % n
		if i == startIndex {
			break
		}
		if nums[i] == target {
			if x < min {
				min = x
			}
			break
		}
	}
	if min == math.MaxInt {
		return -1
	}

	return min
}

func solveQueries(nums []int, queries []int) []int {
	var res []int
	for _, q := range queries {
		res = append(res, closestTarget(nums, nums[q], q))
	}

	fmt.Println(res)
	return res
}

func main() {
	fmt.Println(solveQueries([]int{1, 3, 1, 4, 1, 3, 2}, []int{0, 3, 5}))
}
