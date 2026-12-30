package main

import "fmt"

func findLucky(arr []int) int {
	max := -1
	counts := make(map[int]int, 0)
	for _, x := range arr {
		if _, ok := counts[x]; ok {
			counts[x]++
		} else {
			counts[x] = 1
		}
	}

	for k, v := range counts {
		if k == v && k > max {
			max = k
		}
	}

	return max
}

func main() {
	fmt.Println(findLucky([]int{2, 2, 3, 4}))
	fmt.Println(findLucky([]int{1, 2, 2, 3, 3, 3}))
	fmt.Println(findLucky([]int{2, 2, 2, 3, 3}))
}
