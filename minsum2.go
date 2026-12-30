package main

import "fmt"

func minSum(nums1 []int, nums2 []int) int64 {
	zeros1 := 0
	zeros2 := 0
	var sum1, sum2 int64

	for _, n := range nums1 {
		if n == 0 {
			zeros1++
		}
		sum1 += int64(n)
	}

	for _, n := range nums2 {
		if n == 0 {
			zeros2++
		}
		sum2 += int64(n)
	}

	sum1 += int64(zeros1)
	sum2 += int64(zeros2)

	if sum1 == sum2 {
		return sum1
	}

	if zeros1 > 0 && sum1 < sum2 {
		return sum2
	}

	if zeros2 > 0 && sum2 < sum1 {
		return sum1
	}

	if (zeros1 == 0 && sum1 < sum2) || (zeros2 == 0 && sum2 < sum1) {
		return -1
	}

	return -1
}

func main() {
	fmt.Println("vim-go")
}
