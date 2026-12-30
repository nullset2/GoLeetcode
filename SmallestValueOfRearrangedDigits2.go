package main

import (
	"fmt"
)

func merge(l []int64, r []int64) []int64 {
	i, j := 0, 0

	merged := make([]int64, 0)

	for i < len(l) && j < len(r) {
		if l[i] < r[j] {
			merged = append(merged, l[i])
			i++
		} else {
			merged = append(merged, r[j])
			j++
		}
	}

	for i < len(l) {
		merged = append(merged, l[i])
		i++
	}

	for j < len(r) {
		merged = append(merged, r[j])
		j++
	}

	return merged

}

func mergesort(combinations []int64) []int64 {
	if len(combinations) <= 1 {
		return combinations
	}

	m := len(combinations) / 2
	l := mergesort(combinations[:m])
	r := mergesort(combinations[m:])

	return merge(l, r)
}

func smallestNumber(num int64) int64 {
	negative := num < 0
	digits := make([]int64, 0)
	if negative {
		num = -1 * num
	}
	for num > 0 {
		d := num % 10
		digits = append(digits, d)
		num = num / 10
	}

	digits = mergesort(digits)
	res := int64(0)
	if negative {
		for i := len(digits) - 1; i >= 0; i-- {
			res = res*10 + digits[i]
		}
	} else {
		if len(digits) != 0 && digits[0] == 0 {
			for i := 0; i < len(digits); i++ {
				if digits[i] > 0 {
					digits[0], digits[i] = digits[i], digits[0]
					break
				}
			}
		}

		for i := 0; i < len(digits); i++ {
			res = res*10 + digits[i]
		}
	}

	if negative {
		res = -1 * res
	}
	return res
}

func main() {
	fmt.Println(smallestNumber(-82547960))
	fmt.Println(smallestNumber(310))
}
