package main

import "fmt"

func compareMaps(m1 map[int]int, m2 map[int]int) bool {
	if len(m1) != len(m2) {
		return false
	}
	for k, v := range m1 {
		if vv, ok := m2[k]; !ok || vv != v {
			return false
		}
	}

	return true
}

func reorderedPowerOf2(n int) bool {
	count := make(map[int]int, 0)

	for n > 0 {
		d := n % 10
		if _, ok := count[d]; ok {
			count[d] += 1
		} else {
			count[d] = 1
		}
		n = n / 10
	}

	fmt.Println(count)

	pow := 1
	for pow < 1000000000 {
		powercount := make(map[int]int, 0)
		aux := pow
		for aux > 0 {
			d := aux % 10
			if _, ok := powercount[d]; ok {
				powercount[d] += 1
			} else {
				powercount[d] = 1
			}
			aux = aux / 10
		}

		found := compareMaps(count, powercount)

		if found {
			return true
		}

		pow = 2 * pow
	}
	return false
}

func main() {
	fmt.Println(reorderedPowerOf2(1))
	fmt.Println(reorderedPowerOf2(10))
}
