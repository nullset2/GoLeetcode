package main

import "fmt"

func generateMatrix(n int) [][]int {
	i := 0
	j := 0
	curr := 1
	mat := make([][]int, n)
	for i := range mat {
		mat[i] = make([]int, n)
	}

	for {
		for j < n {
			mat[i][j] = curr
			if j+1 == n || mat[i][j+1] != 0 {
				break
			}
			j++
			curr++
		}

		for i < n {
			mat[i][j] = curr
			if i+1 == n || mat[i+1][j] != 0 {
				break
			}
			i++
			curr++
		}

		for j > 0 {
			mat[i][j] = curr
			if j-1 < 0 || mat[i][j-1] != 0 {
				break
			}
			j--
			curr++
		}

		for i > 0 {
			mat[i][j] = curr
			if i-1 < 0 || mat[i-1][j] != 0 {
				break
			}
			i--
			curr++
		}

		allvisited := true
		for i := range mat{
			for j := range mat[i] {
				if mat[i][j] == 0 {
					allvisited = false
				}
			}
		}

		if allvisited ||
			i-1 >= 0 && mat[i-1][j] != 0 &&
				i+1 < n && mat[i+1][j] != 0 &&
				j-1 >= 0 && mat[i][j-1] != 0 &&
				j+1 < n && mat[i][j+1] != 0 {
			break
		}
	}
	return mat
}

func main() {
	fmt.Println(generateMatrix(1))
	fmt.Println(generateMatrix(2))
	fmt.Println(generateMatrix(3))
	fmt.Println(generateMatrix(4))
}
