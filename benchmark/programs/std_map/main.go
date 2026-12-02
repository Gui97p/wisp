//go:build ignore

package main

import "fmt"

const COUNT = 1000000
const STEP uint64 = 0x9E3779B97F4A7C15

func main() {
	m := map[uint64]int{}
	for i := 0; i < COUNT; i++ {
		m[uint64(i)*STEP] = i
	}

	hits := 0
	for i := 0; i < COUNT; i++ {
		hits += m[uint64(i)*STEP]
	}

	misses := 0
	for i := COUNT; i < COUNT*2; i++ {
		if v, ok := m[uint64(i)*STEP]; ok {
			misses += v
		} else {
			misses++
		}
	}

	for i := 0; i < COUNT; i++ {
		if i%2 == 0 {
			delete(m, uint64(i)*STEP)
		}
	}

	present := 0
	for i := 0; i < COUNT; i++ {
		if _, ok := m[uint64(i)*STEP]; ok {
			present++
		}
	}

	fmt.Println(hits, misses, present, len(m))
}
