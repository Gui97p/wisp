//go:build ignore

package main

import "fmt"

const SIZE = 4194304
const REPEAT = 16

func isDigit(c byte) bool { return c >= '0' && c <= '9' }
func isUpper(c byte) bool { return c >= 'A' && c <= 'Z' }
func isAlpha(c byte) bool { return isUpper(c) || (c >= 'a' && c <= 'z') }
func isSpace(c byte) bool { return c == ' ' || (c >= '\t' && c <= '\r') }
func isHex(c byte) bool {
	return isDigit(c) || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

func main() {
	buf := make([]byte, SIZE)
	var x uint64 = 88172645463325252
	for i := 0; i < SIZE; i++ {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		buf[i] = byte(x & 255)
	}
	digits, alpha, spaces, upper, hex := 0, 0, 0, 0, 0
	for r := 0; r < REPEAT; r++ {
		for _, c := range buf {
			if isDigit(c) {
				digits++
			}
			if isAlpha(c) {
				alpha++
			}
			if isSpace(c) {
				spaces++
			}
			if isUpper(c) {
				upper++
			}
			if isHex(c) {
				hex++
			}
		}
	}
	fmt.Println(digits, alpha, spaces, upper, hex)
}
