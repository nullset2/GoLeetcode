package main

import "fmt"

func productQueries(n int, queries [][]int) []int {
	powers := make([]int, 0)
	answers := make([]int, 0)

	for _, q := range queries {
		l := q[0]
		r := q[1]
		sum := 1

		if l == r {
			sum *= powers[l]
			answers = append(answers, sum%(10e9+7))
			continue
		}

		for i := l; i <= r; i++ {
			sum *= powers[i]
		}
		answers = append(answers, sum%(10e9+7))
	}

	return answers
}

func main() {
	fmt.Println(productQueries(15, [][]int{[]int{0, 1}, []int{2, 2}, []int{0, 3}}))

	fmt.Println(productQueries(2, [][]int{[]int{0, 0}}))
}
