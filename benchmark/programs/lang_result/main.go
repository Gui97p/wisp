//go:build ignore

package main

import "fmt"

const ROUNDS = 3000000
const MOD = 1000003

type Mat struct {
	cell [16]int
}

func identity() (m Mat) {
	for i := 0; i < 4; i++ {
		m.cell[i*5] = 1
	}
	return
}

func step(k int) (m Mat) {
	for i := 0; i < 16; i++ {
		m.cell[i] = (i * k) % 7
	}
	m.cell[0] = k%5 + 1
	return
}

func mul(a, b Mat) (r Mat) {
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			s := 0
			for k := 0; k < 4; k++ {
				s += a.cell[i*4+k] * b.cell[k*4+j]
			}
			r.cell[i*4+j] = s % MOD
		}
	}
	return
}

func divmod(a, b int) (q, r int) {
	q = a / b
	r = a % b
	return
}

func main() {
	acc := identity()
	sum := 0
	for i := 1; i <= ROUNDS; i++ {
		acc = mul(acc, step(i))
		q, r := divmod(acc.cell[5]+i, 7)
		sum += q + r
	}
	trace := 0
	for i := 0; i < 4; i++ {
		trace += acc.cell[i*5]
	}
	fmt.Println(trace, sum)
}
