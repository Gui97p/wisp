//go:build ignore

package main

import "fmt"

const ROUNDS = 1000000

func main() {
	total := 0
	for i := 1; i <= ROUNDS; i++ {
		n := 16 + (i & 255)
		a := make([]byte, n)
		for k := range a {
			a[k] = 7
		}
		b := make([]byte, n)
		copy(b, a)
		total += int(b[n-1]) + n
	}
	fmt.Println(total)
}
