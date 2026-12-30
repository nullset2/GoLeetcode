package main

import "fmt"

func lengthAfterTransformations(s string, t int) int {
	x := ""
	fmt.Println(s)
	for i := 0; i < t; i++ {
		x = ""
		for j := range s {
			if s[j] == 'z' {
				x = x + "ab"
			} else {
				x = x + string(s[j]+1)
			}
		}
		s = x
		fmt.Println(x)
	}

	return len(s) % (10e9 + 7)
}

func main() {
	fmt.Println(lengthAfterTransformations("abcyy", 2))
	fmt.Println(lengthAfterTransformations("azbk", 1))
}
