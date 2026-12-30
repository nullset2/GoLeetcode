package main

import (
	"fmt"
	"math"
)

func Binomial(n, k int64) int64 {
	e := int64(0)
	if k == 0 {
		return 1
	} else if int64(math.Pow(2, float64(k))) > n {
		return Binomial(n, n-k)
	} else {
		e = n - k + 1
		for i := int64(2); i < k+1; i++ {
			e *= n - k + i
			e /= i
		}
	}
	return e
}

func zeroFilledSubarray(nums []int) int64 {
	subarrays := int64(0)
	i := 0
	lengths := make([]int, 0)
	for ; i < len(nums); i++ {
		if nums[i] == 0 {
			l := 0
			for ; i < len(nums) && nums[i] == 0; i++ {
				l++
			}
			lengths = append(lengths, l)
		}
	}
	fmt.Println(lengths)

	for _, l := range lengths {
		for k := 1; k <= l; k++ {
			subarrays += Binomial(int64(l), int64(k))
		}
	}

	return subarrays
}

func main() {
	fmt.Println(zeroFilledSubarray([]int{1, 3, 0, 0, 2, 0, 0, 4}))
	fmt.Println(zeroFilledSubarray([]int{0, 0, 0, 2, 0, 0}))
}
