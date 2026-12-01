//go:build ignore

package main

import "fmt"

const COUNT = 1024
const ROUNDS = 40000

type Shape interface {
	Area() int
	Grow(by int)
}

type Square struct{ side int }

func (s *Square) Area() int { return s.side * s.side }
func (s *Square) Grow(by int) { s.side = (s.side+by)%97 + 1 }

type Rect struct{ w, h int }

func (r *Rect) Area() int { return r.w * r.h }
func (r *Rect) Grow(by int) {
	r.w = (r.w+by)%89 + 1
	r.h = (r.h+2*by)%83 + 1
}

func main() {
	var squares [COUNT]Square
	var rects [COUNT]Rect
	var shapes [COUNT]Shape
	for i := 0; i < COUNT; i++ {
		squares[i] = Square{side: i%50 + 1}
		rects[i] = Rect{w: i%40 + 1, h: i%30 + 1}
		if i%2 == 0 {
			shapes[i] = &squares[i]
		} else {
			shapes[i] = &rects[i]
		}
	}

	total := 0
	for round := 0; round < ROUNDS; round++ {
		for i := 0; i < COUNT; i++ {
			total += shapes[i].Area()
			shapes[i].Grow(round%5 + 1)
		}
	}
	fmt.Println(total)
}
