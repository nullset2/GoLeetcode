package main

import (
	"fmt"
	"math"
)

func checkOverlap(radius int, xCenter int, yCenter int, x1 int, y1 int, x2 int, y2 int) bool {
	minDist := 9999999.9
	for y := y1; y <= y2; y++ {
		for x := x1; x <= x2; x++ {
			d := math.Sqrt(
				math.Pow(float64(x)-float64(xCenter), 2) +
					math.Pow(float64(y)-float64(yCenter), 2))
			if d < minDist {
				minDist = d
			}
		}
	}
	return minDist <= float64(radius)
}

func main() {
	fmt.Println(checkOverlap(1, 0, 0, 1, -1, 3, 1))
	fmt.Println(checkOverlap(1595, 4130, -6045, -2064, -5197, -849, -4198))
}
