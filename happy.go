package main

import "fmt"

func digits(n int) []int {
	result := make([]int, 0)
	for n > 0 {
		d := n % 10
		result = append(result, d)
		n = n / 10
	}
	return result
}

func isHappy(n int) bool {
	seen := make(map[int]int, 0)
	for {
		seen[n] = 1
		digits := digits(n)
		t := 0
		for _, d := range digits {
			sq := d * d
			t += sq
		}
		if _, ok := seen[t]; ok {
			return false
		}
		if t == 1 {
			return true
		}
		n = t
	}
	return false
}

func main() {
	fmt.Println(isHappy(19))
	fmt.Println(isHappy(2))
	fmt.Println(isHappy(7))
	fmt.Println(isHappy(4))
}
