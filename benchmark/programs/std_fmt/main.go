//go:build ignore

package main

import (
	"fmt"
	"strconv"
)

const ROUNDS = 1000000

func main() {
	buf := make([]byte, 0, 64)
	width, sum, written := 0, 0, 0
	for i := 1; i <= ROUNDS; i++ {
		buf = strconv.AppendInt(buf[:0], int64(i*7919-1000000), 10)
		width += len(buf)
		v, _ := strconv.Atoi(string(buf))
		sum += v
	}
	for i := 1; i <= ROUNDS; i++ {
		buf = fmt.Appendf(buf[:0], "%d %d", i, i*3)
		written += len(buf)
	}
	fmt.Println(width, sum, written)
}
