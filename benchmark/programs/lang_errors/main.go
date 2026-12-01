//go:build ignore

package main

import (
	"errors"
	"fmt"
)

const ROUNDS = 40000000

var ErrOdd = errors.New("odd")
var ErrBig = errors.New("big")

func check(i int) (int, error) {
	if i%4 == 3 {
		return 0, ErrOdd
	}
	if i%1000 == 0 {
		return 0, ErrBig
	}
	return i * 2, nil
}

func find(i int) (int, bool) {
	if i%5 == 0 {
		return 0, false
	}
	return i / 5, true
}

func pass(i int) (int, error) {
	v, err := check(i)
	if err != nil {
		return 0, err
	}
	return v + 1, nil
}

func main() {
	ok, odd, big, total, missing := 0, 0, 0, 0, 0
	for i := 1; i <= ROUNDS; i++ {
		v, err := pass(i)
		if err == nil {
			ok++
			total += v
		} else if err == ErrOdd {
			odd++
		} else {
			big++
		}
		if f, found := find(i); found {
			missing += f
		} else {
			missing += -1
		}
	}
	fmt.Println(ok, odd, big, total, missing)
}
