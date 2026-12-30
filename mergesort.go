package main

import "fmt"

func merge(l []int, r []int) []int {
	n := make([]int, len(l)+len(r))

	i := 0
	j := 0
	k := 0
	for i < len(l) && j < len(r) {
		if l[i] < r[j] {
			n[k] = l[i]
			i++
		} else {
			n[k] = r[j]
			j++
		}
		k++
	}

	for i < len(l) {
		n[k] = l[i]
		i++
		k++
	}

	for j < len(r) {
		n[k] = r[j]
		j++
		k++
	}

	return n
}

func mergesort(arr []int) []int {
	if len(arr) == 1 {
		return arr
	}
	return merge(mergesort(arr[:len(arr)/2]), mergesort(arr[len(arr)/2:]))
}

func main() {
	fmt.Println(mergesort([]int{999, 300, 100, 10, 1, 0, -1, -100, -999}))
}
