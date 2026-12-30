package main

import "fmt"

func findFinalValue(nums []int, original int) int {
	seen := make(map[int]int, 0)

	for _, x := range nums {
		seen[x]++
	}

	for {

		fmt.Println(seen)
		if v := seen[original]; v > 0 {
			seen[original]--
			original *= 2
			seen[original]++
		} else {
			break
		}
	}

	return original
}

func main() {
	fmt.Println(findFinalValue([]int{5, 3, 6, 1, 12}, 3))
}
