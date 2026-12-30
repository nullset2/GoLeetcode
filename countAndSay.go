package main

import (
	"fmt"
	"strconv"
)

func expand(s string) string {
	var r string
	for i := 0; i < len(s); i++ {
		count := 0
		for j := i; j < len(s) && s[i] == s[j]; j++ {
			count++
			i = j
		}
		r += strconv.Itoa(count)
		r += string(s[i])
	}
	return r
}

func countAndSay(n int) string {
	result := ""
	for i := 1; i <= n; i++ {
		if i == 1 {
			result = "1"
			continue
		}
		result = expand(result)
	}
	return result
}

func main() {
	fmt.Println(countAndSay(4))
	fmt.Println(countAndSay(10))
}
