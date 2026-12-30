package main

import (
	"fmt"
	"strings"
)

func filter(arr []string) []string {
	filtered := make([]string, 0)
	for _, s := range arr {
		if len(s) == 0 {
			continue
		}
		filtered = append(filtered, s)
	}

	return filtered
}

func lengthOfLastWord(s string) int {
	parts := strings.Split(s, " ")
	parts = filter(parts)

	if len(parts) == 0 {
		return 0
	}
	return len(parts[len(parts)-1])
}

func main() {
	fmt.Println(lengthOfLastWord("Hello World"))
	fmt.Println(lengthOfLastWord("   fly me   to   the moon  "))
	fmt.Println(lengthOfLastWord("luffy is still joyboy"))
}
