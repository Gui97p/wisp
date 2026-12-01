//go:build ignore

package main

import (
	"cmp"
	"fmt"
)

const ROUNDS = 30000000

func total(xs ...int) int {
	t := 0
	for _, x := range xs {
		t += x
	}
	return t
}

func biggest[T cmp.Ordered](xs ...T) T {
	best := xs[0]
	for _, x := range xs {
		if x > best {
			best = x
		}
	}
	return best
}

func main() {
	a := [6]int{3, 1, 4, 1, 5, 9}
	sum := 0
	for i := 0; i < ROUNDS; i++ {
		a[i%6] = i % 11
		sum += total(a[:]...) + biggest(a[:]...) + total(i, 2, 3)
	}
	fmt.Println(sum)
}
