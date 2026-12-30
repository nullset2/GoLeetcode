package main

import (
	"fmt"
	"strconv"
)

func aux(i int, original string, accumulator string, used []bool, set []int64) []int64 {
	if len(original) == len(accumulator) {
		if accumulator[0] == '0' {
			return set
		}
		n, _ := strconv.ParseInt(accumulator, 10, 64)
		set = append(set, n)
		return set
	}

	for i, l := range original {
		if !used[i] {
			used[i] = true
			current := accumulator + string(l)
			set = aux(i+1, original, current, used, set)
			current = current[:len(current)-1]
			used[i] = false
		}
	}
	return set
}

func generateCombinations(s string) []int64 {
	return aux(0, s, "", make([]bool, len(s)), []int64{})
}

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
	if len(combinations) == 1 {
		return combinations
	}

	m := len(combinations) / 2
	l := mergesort(combinations[:m])
	r := mergesort(combinations[m:])

	return merge(l, r)
}

func smallestNumber(num int64) int64 {
	s := strconv.FormatInt(num, 10)
	combinations := generateCombinations(s)
	combinations = mergesort(combinations)
	return combinations[0]
}

func main() {
	fmt.Println(smallestNumber(310))
	fmt.Println(smallestNumber(-82547960))
}
