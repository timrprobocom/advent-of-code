package main

import (
	"fmt"
	"slices"

	"aoc/tools"
	_ "embed"
)

var DEBUG bool = false
var TEST bool = false
var test = `
groovyyoyo`[1:]

// """roygbvroygbvroygbvroygbvroygbvroygbvroygbvroygbv"""
// This is a ring modulo 6.

//go:embed day02.txt
var live string

var xlate = map[byte]int8 {
	'r': 0,
	'o': 1,
	'y': 2,
	'g': 3,
	'b': 4,
	'v': 5,
}

func translate( s string ) []int8 {
	out := make([]int8, len(s))
	for i := range len(s) {
		out[i] = xlate[s[i]]
	}
	return out
}

func compute( xl []int8 ) int {
    pt := 0
	for _,i := range xl {
		pos := int8(pt % 6)
		if( i <= pos ) {
			pt += int(6 - (pos - i))
		} else {
			pt += int(i - pos)
		}
	}
	return pt
}

func part1(data string) int {
	xl := translate(data)
	return compute(xl)
}

func part2(data string) int {
	xl := translate(data)
	slices.SortFunc( xl, func(a, b int8) int {
		return int((6-a)%6 - (6-b)%6)
	})
	return compute(xl)
}

func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)

	fmt.Println("Part 1:", part1(input))
	fmt.Println("Part 2:", part2(input))
}
