package main

import "fmt"

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func minimumArea(grid [][]int) int {
	mini, maxi := len(grid), 0
	minj, maxj := len(grid[0]), 0

	for i, row := range grid {
		for j := range row {
			if grid[i][j] == 1 {
				mini = min(mini, i)
				maxi = max(maxi, i)
				minj = min(minj, j)
				maxj = max(maxj, j)
			}
		}
	}

	return (maxi - mini + 1) * (maxj - minj + 1)
}

func main() {
	fmt.Println(minimumArea([][]int{[]int{0, 1, 0}, []int{1, 0, 1}}))
}
