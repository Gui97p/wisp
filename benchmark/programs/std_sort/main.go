//go:build ignore

package main

import (
	"fmt"
	"slices"
)

const COUNT = 1000000

func main() {
	items := make([]int, COUNT)
	var x uint64 = 88172645463325252
	for i := 0; i < COUNT; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		items[i] = int(x >> 44)
	}

	slices.Sort(items)

	ordered := 0
	checksum := 0
	for i := 1; i < COUNT; i++ {
		if items[i-1] <= items[i] {
			ordered++
		}
		checksum += items[i] * (i % 7)
	}
	found := 0
	for i := 0; i < COUNT/10; i++ {
		if _, ok := slices.BinarySearch(items, items[i*10]); ok {
			found++
		}
	}
	fmt.Println(ordered, checksum, found)
}
