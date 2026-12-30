package main

import "fmt"

func maxSubArray(nums []int) int {
	n := len(nums)
	p := make([]int, n+1)
	for i := 1; i < len(p); i++ {
		p[i] = p[i-1] + nums[i-1]
	}
	max := -999999
	for i := range p {
		for j := i + 1; j <= n; j++ {
			curr := p[j] - p[i]
			if curr > max {
				max = curr
			}
		}
	}
	return max
}

func main() {
	fmt.Println(maxSubArray([]int{5, 4, -1, 7, 8}))
	fmt.Println(maxSubArray([]int{-2, 1, -3, 4, -1, 2, 1, -5, 4}))
}
