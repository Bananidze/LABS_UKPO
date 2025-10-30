package main

import (
	"fmt"
	"math"
)

func main() {
	var x, result float64
	fmt.Println("x\tf(x)")
	for x = -0.4; x <= 1.3; x += 0.1 {
		if x <= 0.5 {
			result = math.Sin(math.Pi / 2)
		} else {
			result = math.Sin((x - 1) * math.Pi / 2)
		}
		fmt.Printf("%.1f\t%.6f\n", x, result)
	}
}
