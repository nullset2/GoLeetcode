package main

import "fmt"

func sum(arr []int) int64 {
	var s int64

	for _, n := range arr {
		s += int64(n)
	}
	return s
}

func minSum(nums1 []int, nums2 []int) int64 {
	z1 := make([]int, 0)
	z2 := make([]int, 0)
	for i, c := range nums1 {
		if c == 0 {
			z1 = append(z1, i)
		}
	}

	for i, c := range nums2 {
		if c == 0 {
			z2 = append(z2, i)
		}
	}

	//step 0
	for _, z := range z1 {
		nums1[z]++
	}

	for _, z := range z2 {
		nums2[z]++
	}

	s1 := sum(nums1)
	s2 := sum(nums2)

	if s1 == s2 {
		return s1
	} else if len(z1) != 0 && s1 < s2 {
		return s2
	} else if len(z2) != 0 && s2 < s1 {
		return s1
	} else if len(z2) == 0 && s2 < s1 {
		return -1
	} else if len(z1) == 0 && s1 < s2 {
		return -1
	} else if len(z1) == 0 && len(z2) == 0 {
		return -1
	}

	found := false

	for !found {
		fmt.Println(nums1, nums2)
		for _, z := range z1 {
			nums1[z]++
			s1 = sum(nums1)
			s2 = sum(nums2)

			if s1 == s2 {
				found = true
				break
			}
		}

		for _, z := range z2 {
			nums2[z]++
			s1 = sum(nums1)
			s2 = sum(nums2)

			if s1 == s2 {
				found = true
				break
			}
		}
	}

	return s1
}

func main() {
	fmt.Println(minSum([]int{3, 2, 0, 1, 0}, []int{6, 5, 0}))
	fmt.Println(minSum([]int{2, 0, 2, 0}, []int{1, 4}))
	fmt.Println(minSum([]int{2, 2}, []int{1, 4}))
	fmt.Println(minSum([]int{2, 2, 0}, []int{1, 4}))
}
