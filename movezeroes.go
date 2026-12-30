package main

import "fmt"

func moveZeroes(nums []int) {
	j := 0
	zeroes := 0

	for i := range nums {
		if nums[i] != 0 {
			nums[j] = nums[i]
			j++
		} else {
			zeroes++
		}
	}

	for i := len(nums) - 1; zeroes > 0; zeroes-- {
		nums[i] = 0
		i--
	}

	fmt.Println(nums)

}

func main() {
	moveZeroes([]int{0, 1, 0, 3, 12})
}
