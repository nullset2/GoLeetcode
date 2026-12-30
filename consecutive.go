package main

import "fmt"

func threeConsecutiveOdds(arr []int) bool {
	for i := range arr {
		if i+1 < len(arr) && i+2 < len(arr) && arr[i]%3 != 0 && arr[i+1]%2 != 0 && arr[i+2]%2 != 0 {
			return true
		}
	}
	return false
}

func main() {
	fmt.Println(threeConsecutiveOdds([]int{1, 2, 34, 3, 4, 5, 7, 23, 12}))
	fmt.Println(threeConsecutiveOdds([]int{2, 6, 4, 1}))
}
