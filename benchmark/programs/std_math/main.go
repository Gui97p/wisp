//go:build ignore

package main

import (
	"fmt"
	"math"
)

const ROUNDS = 20000000

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func main() {
	acc := 0
	big := 0
	for i := 1; i <= ROUNDS; i++ {
		v := i*37%2001 - 1000
		acc += abs(v) + min(max(v, -100), 100)
		x := float64(i)*0.5 - 1000.0
		if !math.IsNaN(x) && math.Abs(x) > 10.0 {
			big++
		}
	}
	fmt.Println(acc, big)
}
