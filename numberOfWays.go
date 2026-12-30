package main

import (
	"fmt"
	"math"
)

func numberOfWays(n int, x int) int {
	dp := make([][]int64, 301)
	for i := range dp {
		dp[i] = make([]int64, 301)
	}
	dp[0][0] = 1

	for i := 1; i <= n; i++ {
		curr := int64(math.Pow(float64(i), float64(x)))
		for j := 0; j <= n; j++ {
			dp[i][j] = dp[i-1][j]
			if j >= int(curr) {
				dp[i][j] = (dp[i][j] + dp[i-1][j-int(curr)]) % (1e9 + 7)
			}
		}
	}
	return int(dp[n][n])
}

func main() {
	fmt.Println(numberOfWays(4, 1))
	fmt.Println(numberOfWays(10, 2))
	fmt.Println(numberOfWays(160, 3))
}
