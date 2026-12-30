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
	visited := make([][]bool, n)
	for i := range mat {
		visited[i] = make([]bool, n)
	}

	for {
		for j < n {
			mat[i][j] = curr
			visited[i][j] = true
			if j+1 == n || visited[i][j+1] {
				break
			}
			j++
			curr++
		}

		for i < n {
			mat[i][j] = curr
			visited[i][j] = true
			if i+1 == n || visited[i+1][j] {
				break
			}
			i++
			curr++
		}

		for j > 0 {
			mat[i][j] = curr
			visited[i][j] = true
			if j-1 < 0 || visited[i][j-1] {
				break
			}
			j--
			curr++
		}

		for i > 0 {
			mat[i][j] = curr
			visited[i][j] = true
			if i-1 < 0 || visited[i-1][j] {
				break
			}
			i--
			curr++
		}

		allvisited := true
		for i := range visited {
			for j := range visited[i] {
				if !visited[i][j] {
					allvisited = false
				}
			}
		}

		if allvisited ||
			i-1 >= 0 && visited[i-1][j] &&
				i+1 < n && visited[i+1][j] &&
				j-1 >= 0 && visited[i][j-1] &&
				j+1 < n && visited[i][j+1] {
			break
		}
	}
	return mat
}

func main() {
	fmt.Println(generateMatrix(2))
	fmt.Println(generateMatrix(3))
	fmt.Println(generateMatrix(4))
}
