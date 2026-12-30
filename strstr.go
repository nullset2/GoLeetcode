package main

import "fmt"

func strStr(haystack string, needle string) int {
	if len(needle) > len(haystack) {
		return -1
	}
	for i := 0; i < len(haystack); i++ {
		if haystack[i] == needle[0] {
			found := true
			for j := 0; j < len(needle); j++ {
				if i+j < len(haystack) && haystack[i+j] != needle[j] {
					found = false
					break
				}
			}
			if found {
				return i
			}
		}
	}
	return -1
}

func main() {
	fmt.Println(strStr("mississippi", "issipi"))
}
