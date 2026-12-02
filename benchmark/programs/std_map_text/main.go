//go:build ignore

package main

import (
	"fmt"
	"unsafe"
)

const COUNT = 500000

func main() {
	text := make([]byte, COUNT*16)
	for i := 0; i < COUNT*2; i++ {
		at := i * 8
		text[at] = 'k'
		n := i
		for d := 0; d < 7; d++ {
			text[at+7-d] = byte('0' + n%10)
			n /= 10
		}
	}
	key := func(i int) string {
		return unsafe.String(&text[i*8], 8)
	}

	m := map[string]int{}
	for i := 0; i < COUNT; i++ {
		m[key(i)] = i
	}

	hits := 0
	for i := 0; i < COUNT; i++ {
		hits += m[key(i)]
	}

	misses := 0
	for i := COUNT; i < COUNT*2; i++ {
		if v, ok := m[key(i)]; ok {
			misses += v
		} else {
			misses++
		}
	}

	for i := 0; i < COUNT; i++ {
		if i%2 == 0 {
			delete(m, key(i))
		}
	}

	present := 0
	for i := 0; i < COUNT; i++ {
		if _, ok := m[key(i)]; ok {
			present++
		}
	}

	fmt.Println(hits, misses, present, len(m))
}
