package main

import "fmt"

func lengthOfLongestSusbtring(s string) int {
	max := 0
	if len(s) == 0 {
		return max
	}
	for i, _ := range s {
		set := make(map[rune]bool, 0)
		k := 0

		for _, d := range s[i:] {
			if _, ok := set[d]; ok {
				break
			}
			set[d] = true
			k++

			if k > max {
				max = k
			}
		}
	}
	return max
}

func main() {
	fmt.Println(lengthOfLongestSusbtring("abcabcab"))
	fmt.Println(lengthOfLongestSusbtring("bbbbbbb"))
	fmt.Println(lengthOfLongestSusbtring("au"))
	fmt.Println(lengthOfLongestSusbtring("a"))
	fmt.Println(lengthOfLongestSusbtring("pwwkew"))
}
