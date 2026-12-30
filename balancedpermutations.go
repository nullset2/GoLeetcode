package main

import (
	"fmt"
	"slices"
)

func aux(original string, used []bool, accumulator string, set []string) []string {
	if len(accumulator) == len(original) {
		set = append(set, accumulator)
		return set
	}

	for i, c := range original {
		if used[i] {
			continue
		}
		used[i] = true
		set = aux(original, used, accumulator+string(c), set)
		used[i] = false
	}

	return set
}

func getPermutations(s string) []string {
	used := make([]bool, len(s))
	return aux(s, used, "", []string{})
}

func countBalancedPermutations(num string) int {
	p := getPermutations(num)
	result := make([]string, 0)

	for _, x := range p {
		sumEvens := 0
		sumOdds := 0
		for i, c := range x {
			n := int(c - '0')
			if i%2 == 0 {
				sumEvens += n
			} else {
				sumOdds += n
			}
		}

		if sumEvens == sumOdds {
			result = append(result, x)
		}
	}

	slices.Sort(result)
	result = slices.Compact(result)

	return len(result) % (10e9 + 7)
}

func main() {
	fmt.Println(countBalancedPermutations("123"))
	fmt.Println(countBalancedPermutations("112"))
}
