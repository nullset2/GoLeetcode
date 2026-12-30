package main

import "fmt"

func isZeroArray(nums []int, queries [][]int) bool {
	n := len(nums)
	D := make([]int, n+1)

	for _, q := range queries {
		i := q[0]
		j := q[1]

		D[i] += 1
		D[j+1] -= 1
	}

	t := make([]int, len(D))
	c := 0
	for i := 0; i < len(D); i++ {
		c += D[i]
		t[i] = c
	}

	for i := 0; i < n; i++ {
		if t[i] < nums[i] {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(isZeroArray([]int{1, 0, 1}, [][]int{{0, 2}}))
	fmt.Println(isZeroArray([]int{4, 3, 2, 1}, [][]int{{0, 2}}))
}
