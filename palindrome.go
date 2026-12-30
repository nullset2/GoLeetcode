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

func main() {
	fmt.Println(isPalindrome("abracadabra"))
	fmt.Println(isPalindrome("aba"))
	fmt.Println(isPalindrome("abba"))
	fmt.Println(isPalindrome("abbac"))
}
