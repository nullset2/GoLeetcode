package main

import "fmt"

func subarraySum(nums []int, k int) int {
	subarrays := make([][]int, 0)

	for i := 0; i < len(nums); i++ {
		for j := i; j < len(nums); j++ {
			subarrays = append(subarrays, nums[i:j+1])
		}
	}

	count := 0

	for _, s := range subarrays {
		sum := 0
		for _, n := range s {
			sum += n
		}
		if sum == k {
			count++
		}
	}

	return count

}

func main() {
	fmt.Println(subarraySum([]int{1, 1, 1}, 2))
	fmt.Println(subarraySum([]int{1, 2, 1}, 3))
}
