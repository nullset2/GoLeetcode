package main

import "fmt"

func makeFancyString(s string) string {
	done := false
	for !done {
		copy := s
		done = true
		for i := range copy {
			if i+1 < len(copy) && i+2 < len(copy) && s[i] == s[i+1] && s[i] == s[i+2] {
				s = s
				done = false
				break
			}
		}
	}
	return s
}

func main() {
	fmt.Println(makeFancyString("leeetcode"))
}
