package main

import (
	"fmt"
	"strconv"
)

func addBinary(a string, b string) string {
	i := len(a) - 1
	j := len(b) - 1
	carry := 0
	result := ""
	for i >= 0 || j >= 0 {
		s1, s2 := 0, 0

		if i >= 0 {
			s1 = int(a[i] - '0')
		}

		if j >= 0 {
			s2 = int(b[j] - '0')
		}

		s := s1 + s2 + carry
		carry = s / 2
		s = s % 2
		result = strconv.Itoa(s) + result
		i--
		j--
	}

	if carry != 0 {
		result = strconv.Itoa(carry) + result
	}

	return result
}

func main() {
	fmt.Println(addBinary("11", "1"))
	fmt.Println(addBinary("1010", "1011"))
}
