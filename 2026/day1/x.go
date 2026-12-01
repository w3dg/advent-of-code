package main

import (
	"fmt"
	"log"
	"os"

	aoc "github.com/w3dg/aocutils"
	heap "github.com/zyedidia/generic/heap"
)

type ValFreq struct {
	v int
	f int
}

func solve(values []int) (int, int) {
	m := make(map[int]int)
	for _, v := range values {
		// zero value for the map keys will be 0 (as type int)
		// so we can blindly add 1 to make the counting work
		m[v] += 1
	}

	s := make([]ValFreq, 0, len(m))
	for v, f := range m {
		s = append(s, ValFreq{v, f})
	}

	// We copy the slice as the heap package uses the slice as an internal slice
	// and so it will be mutated after making the first heap. - See FromSlice
	//
	// We want to keep two heaps separate
	d := make([]ValFreq, len(m))
	copy(d, s)

	maxh := heap.FromSlice(func(a, b ValFreq) bool { return a.f > b.f }, s)
	minh := heap.FromSlice(func(a, b ValFreq) bool { return a.f < b.f }, d)

	r1, r2 := 1, 1
	for range 3 {
		vf, ok := maxh.Pop()
		if !ok {
			panic("Not enough values in heap")
		}
		vf2, ok := minh.Pop()
		if !ok {
			panic("Not enough values in heap")
		}
		r1 *= vf.v
		r2 *= vf2.v
	}

	return r1, r2
}

func main() {
	infile := "./sample.txt"
	arg := os.Args[1:]
	if len(arg) != 0 {
		infile = arg[0]
	}
	lines, err := aoc.ReadFileLines(infile)
	if err != nil {
		log.Fatal("cannot read")
	}

	values := make([]int, len(lines))
	for i := range len(lines) {
		values[i] = aoc.ParseNumOrPanic(lines[i])
	}

	r1, r2 := solve(values)
	fmt.Println("Puzzle 1:", r1, "Puzzle 2:", r2)
}
