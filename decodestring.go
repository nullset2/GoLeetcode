package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

func decodeString(s string) string {
	var sb strings.Builder
	m := regexp.MustCompile(`(\d+)\[((?:[a-z]+|(\d+)\[([a-z]+)\])+)]`)
	t := m.FindAllStringSubmatch(s, -1)
	r := ""
	for _, matches := range t {
		k, _ := strconv.Atoi(matches[1])
		x := matches[2]

		if strings.Contains(x, "[") {
			x = decodeString(x)
		}

		for i := 0; i < k; i++ {
			sb.WriteString(x)
		}
	}

	return r
}

func main() {
	fmt.Println(decodeString("3[k]5[bc]"))
	fmt.Println(decodeString("3[a2[c]]"))
}
