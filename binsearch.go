package main

import "fmt"

func binsearch(array []int, data int) int {
	l := 0
	r := len(array) - 1

	for r >= l {
		fmt.Println(l, r)
		m := (l + r) / 2
		if array[m] == data {
			return m
		} else if array[m] > data {
			r = m - 1
		} else {
			l = m + 1
		}
	}

	return -1
}

func main() {
	fmt.Println(binsearch([]int{-999, -333, -1, 0, 1, 2, 3, 4, 5}, 5))
	fmt.Println(binsearch([]int{-999, -333, -1, 0, 1, 2, 3, 4, 5}, 2))
	fmt.Println(binsearch([]int{-999, -333, -1, 0, 1, 2, 3, 4, 5}, 600))
	fmt.Println(binsearch([]int{-999, -333, -1, 0, 1, 2, 3, 4, 5}, -999))
	fmt.Println(binsearch([]int{-999, -333, -1, 0, 1, 2, 3, 4, 5}, -1000))
}
