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

	for i := range D {
		c += D[i]
		t[i] = c
	}

	for i := range nums {
		if t[i] < nums[i] {
			return false
		}
	}

	return true
}

func main() {
	fmt.Println(isZeroArray([]int{1, 0, 1}, [][]int{{0, 2}}))
	fmt.Println(isZeroArray([]int{1, 2, 3, 4}, [][]int{{1, 3}, {0, 2}}))
}
