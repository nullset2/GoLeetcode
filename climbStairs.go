package main

import "fmt"

func aux(current int, ways *int, total int) {
	if current > total {
		return
	}
	if current == total {
		*ways++
		return
	}
	aux(current+1, ways, total)
	aux(current+2, ways, total)
	return
}

func climbStairs(n int) int {
	var count int
	aux(0, &count, n)
	return count
}

func main() {
	fmt.Println(climbStairs(44))
}
