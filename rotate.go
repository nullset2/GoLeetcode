package main

import "fmt"

func rotate(nums []int, k int) {
	c := make([]int, len(nums))
	for i := range c {
		c[(i+k)%len(nums)] = nums[i]
	}
	for i := range nums {
		nums[i] = c[i]
	}
	fmt.Println(nums)

}

func main() {
	rotate([]int{1, 2, 3, 4, 5, 6, 7}, 3)
}
