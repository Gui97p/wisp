//go:build ignore

package main

import "fmt"

const COUNT = 5000000
const REPEAT = 8

func main() {
	var items []int64
	for i := int64(0); i < COUNT; i++ {
		items = append(items, i*3%1000)
	}

	var sum int64
	for r := 0; r < REPEAT; r++ {
		for _, x := range items {
			sum += x
		}
	}

	var popped int64
	for i := 0; i < 1000000; i++ {
		if len(items) > 0 {
			popped += items[len(items)-1]
			items = items[:len(items)-1]
		}
	}
	fmt.Println(sum, popped, len(items))
}
