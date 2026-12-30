package main

import "fmt"

func merge(nums1, nums2 []int) []int {
	result := make([]int, len(nums1)+len(nums2))

	i, j, k := 0, 0, 0

	for i < len(nums1) && j < len(nums2) {
		if nums1[i] < nums2[j] {
			result[k] = nums1[i]
			i++
			k++
		} else {
			result[k] = nums2[j]
			j++
			k++
		}
	}

	if i == len(nums1) {
		for j < len(nums2) {
			result[k] = nums2[j]
			j++
			k++
		}
	} else if j == len(nums2) {
		for i < len(nums1) {
			result[k] = nums1[i]
			i++
			k++
		}
	}

	return result
}

func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	merged := merge(nums1, nums2)

	mid := len(merged) / 2

	if len(merged)%2 == 0 {
		return float64((merged[mid] + merged[mid+1]) / 2)
	}

	return float64(merged[mid])
}

func main() {
	fmt.Println(findMedianSortedArrays([]int{1, 3}, []int{2}))
}
