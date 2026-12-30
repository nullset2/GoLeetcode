package main

import "fmt"

/*
func rotate(matrix [][]int) [][]int {
	m := len(matrix)
	n := len(matrix[0])
	aux := 0
	for i := 0; i < m; i++ {
		for j := 0; j < n; j++ {
			aux = matrix[j][m-1-i]
			matrix[j][m-1-i] = matrix[i][j]
			matrix[i][j] = aux
		}
	}
	return matrix
}
*/

func rotate(matrix [][]int) [][]int {
	n := len(matrix)

	for layer := 0; layer < n/2; layer++ {
		first := layer
		last := n - 1 - layer
		for i := first; i < last; i++ {
			offset := i - first
			aux := matrix[first][i]
			matrix[first][i] = matrix[last-offset][first]
			matrix[last-offset][first] = matrix[last][last-offset]
			matrix[last][last-offset] = matrix[i][last]
			matrix[i][last] = aux
		}
	}
	return matrix
}

func main() {
	matrix := [][]int{[]int{1, 2, 3}, []int{4, 5, 6}, []int{7, 8, 9}}
	fmt.Println(rotate(matrix))
}
