package main

import (
	"fmt"
	"go/token"
	"go/types"
	"strconv"
)

func eval(input string) int {
	fs := token.NewFileSet()
	tv, err := types.Eval(fs, nil, token.NoPos, input)
	if err != nil {
		panic(err)
	}
	conv, _ := strconv.Atoi(tv.Value.String())
	return conv
}

func Combos(num, answer string, combos *[]string) {
	if len(num) == 0 {
		*combos = append(*combos, answer)
		return
	}

	if len(answer) == 0 {
		// Try all possible lengths for the first number
		for i := 1; i <= len(num); i++ {
			firstNum := num[:i]
			Combos(num[i:], answer+firstNum, combos)
		}
		return
	}

	operators := []string{"+", "-", "*"}

	// Try all possible lengths for the next number
	for i := 1; i <= len(num); i++ {
		nextNum := num[:i]
		for _, op := range operators {
			Combos(num[i:], answer+op+nextNum, combos)
		}
	}
	return
}

func addOperators(num string, target int) []string {
	combos := make([]string, 0)
	res := make([]string, 0)

	Combos(num, "", &combos)

	for _, c := range combos {
		if eval(c) == target {
			res = append(res, c)
		}
	}

	return res
}

func main() {
	fmt.Println(addOperators("3456237490", 9191))
}
