package main

import "fmt"

func subarraySum(nums []int, k int) int {
	count := 0
	sum := make([]int, len(nums)+1)
	for i := 1; i <= len(nums); i++ {
		sum[i] = sum[i-1] + nums[i-1]
	}
	for s := range sum {
		for e := s + 1; e < len(sum); e++ {
			if sum[e]-sum[s] == k {
				count++
			}
		}
	}

	return count
}

func main() {
	fmt.Println(subarraySum([]int{1, 1, 1}, 2))
	fmt.Println(subarraySum([]int{1, 2, 1}, 3))
}
