package main

import (
	"fmt"
	"strconv"
	"strings"
)

func minMaxDifference(num int) int {
	s := strconv.Itoa(num)
	max := 0
	min := 0
	current := 9
	changed := false
	for !changed && current >= 0 {
		for _, c := range s {
			if rune(c) != rune(current) {
				n := strings.ReplaceAll(s, string(c), string(current))
				max, _ = strconv.Atoi(n)
				changed = true
				break
			}
		}
		current--
	}

	s = strconv.Itoa(num)
	current = 0
	changed = false
	for !changed && current <= 9 {
		for i := range s {
			if rune(s[i]) != rune(current) {
				n := strings.ReplaceAll(s, string(rune(s[i])), string(rune(current)))
				min, _ = strconv.Atoi(n)
				changed = true
				break
			}
		}
		current++
	}

	return max - min
}

func main() {
	fmt.Println(minMaxDifference(11891))
}
