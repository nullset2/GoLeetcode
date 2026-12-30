package main

import (
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

func addToArrayForm(num []int, k int) []int {
	conv := ""

	for _, d := range num {
		conv += strconv.Itoa(d)
	}

	fmt.Println(conv)

	s := new(big.Int)
	s, _ = s.SetString(conv, 10)
	kBig := new(big.Int)
	kBig = kBig.SetInt64(int64(k))
	r := big.NewInt(0)
	r = r.Add(s, kBig)
	arr := strings.Split(r.String(), "")
	convarr := make([]int, 0)
	for _, x := range arr {
		y, _ := strconv.Atoi(x)
		convarr = append(convarr, y)
	}

	return convarr
}

func main() {
	fmt.Println(addToArrayForm([]int{1, 2, 6, 3, 0, 7, 1, 7, 1, 9, 7, 5, 6, 6, 4, 4, 0, 0, 6, 3}, 516))
}
