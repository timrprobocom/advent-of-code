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
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`[1:]

//go:embed day01.txt
var live string

func part1(data []int) (int, int) {
	count := make(map[int]int)
	for _, v := range data {
		count[v]++
	}

	// Strike that, reverse it.

	counts := [][]int{}
	for k, v := range count {
		counts = append(counts, []int{v, k})
	}
	slices.SortFunc(counts, func(a, b []int) int { return a[0] - b[0] })
	top := counts[len(counts)-3][1] * counts[len(counts)-2][1] * counts[len(counts)-1][1]
	bot := counts[0][1] * counts[1][1] * counts[2][1]

	return top, bot
}

func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)
	data := tools.GetRowNumbers[int](input)

	pt1, pt2 := part1(data)
	fmt.Println("Part 1:", pt1)
	fmt.Println("Part 2:", pt2)
}
