//go:build ignore

package main

import (
	"fmt"
	"strconv"
)

const ROUNDS = 300000

func main() {
	buf := make([]byte, 0, 64)
	width := 0
	back := 0
	fixed := 0
	for i := 1; i <= ROUNDS; i++ {
		x := float64(i) * 0.37
		buf = strconv.AppendFloat(buf[:0], x, 'f', -1, 64)
		width += len(buf)
		y, _ := strconv.ParseFloat(string(buf), 64)
		back += int(y*100.0 + 0.5)
		buf = strconv.AppendFloat(buf[:0], x, 'f', 3, 64)
		fixed += len(buf)
	}
	fmt.Println(width, back, fixed)
}
