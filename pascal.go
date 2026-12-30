package main

import "fmt"

func generate(numRows int) [][]int {
	result := [][]int{}
	if numRows < 1 {
		return result
	}

	result = append(result, []int{1})

	if numRows == 1 {
		return result
	}

	for j := 0; j < numRows-1; j++ {
		currRow := make([]int, j+2)
		k := len(currRow)
		for i := 0; i < k; i++ {
			if i == 0 || i == k-1 {
				currRow[i] = 1
				continue
			}

			if i-1 >= 0 {
				currRow[i] = result[j][i-1] + result[j][i]
			}
		}

		result = append(result, currRow)
	}

	return result
}

func main() {
	fmt.Println(generate(5))
}
