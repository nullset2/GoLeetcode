package main

import "fmt"

func abs(n int) int {
	if n < 0 {
		return -1 * n
	}

	return n
}

func Subs(s, ans string, result *[]string) {
	if len(s) == 0 {
		*result = append(*result, ans)
		return
	}

	Subs(s[1:], ans+string(s[0]), result)
	Subs(s[1:], ans, result)

	return
}

func isIdeal(s string, k int) bool {
	x := true
	for i := 1; i < len(s); i++ {
		diff := abs(int(s[i] - s[i-1]))
		fmt.Println(diff)
		if diff > k {
			x = false
		}
	}
	return x
}

func longestIdealString(s string, k int) int {
	var subsequences []string
	Subs(s, "", &subsequences)
	fmt.Println(subsequences)
	max := -1
	for _, t := range subsequences {
		if isIdeal(t, k) && len(t) > max {
			max = len(t)
		}
	}

	return max
}

func main() {
	fmt.Println(isIdeal("acbd", 2))
	//fmt.Println(longestIdealString("acfgbd", 2))
}
