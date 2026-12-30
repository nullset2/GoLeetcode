package main

import "fmt"

func isPalindrome(s string) bool {
	n := len(s)
	i := 0
	j := n - 1

	for i < n/2 && j >= n/2 {
		if s[i] != s[j] {
			return false
		}
		i++
		j--
	}

	return true
}

func longestPalindrome(s string) string {
	n := len(s)
	max := ""
	i, j := 0, 1

	for i < n {
		var curr string
		if i+j <= n {
			curr = s[i : i+j]
		} else {
			i++
			j = 1
			continue
		}
		if isPalindrome(curr) && len(curr) > len(max) {
			max = curr
		}
		j++
	}
	return max
}

func main() {
	fmt.Println(longestPalindrome("babad"))
}
