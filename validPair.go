package main

import (
	"fmt"
	"strconv"
)

func findValidPair(s string) string {
	freq := make(map[int]int, 0)
	result := ""

	for i := 0; i < len(s); i++ {
		curr := int(s[i] - '0')
		if _, ok := freq[curr]; ok {
			freq[curr] = freq[curr] + 1
		} else {
			freq[curr] = 1
		}
	}

	for i := 0; i < len(s)-1; i++ {
		curr := int(s[i] - '0')
		next := int(s[i+1] - '0')

		if curr != next {
			if freq[curr] == curr {
				result += strconv.Itoa(curr)
			}
			if freq[next] == next {
				result += strconv.Itoa(next)
			}

			if len(result) == 2 {
				return result
			} else {
				result = ""
			}
		}
	}

	return ""
}

func main() {
	fmt.Println(findValidPair("2523533"))
}
