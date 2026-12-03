package main

import (
	"fmt"
	"strings"

	"aoc/tools"
	_ "embed"
)

var DEBUG bool = false
var TEST bool = false

var test = `
#...#..
.......
..#...#
.......
#...#..
.......
..#...#`[1:]

var test1 = `
..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`[1:]

var test2 = `
#######
#######
#######
#######
#######
#######
#######`[1:]


//go:embed day03.txt
var live string

func part1(data []string) int {
	W := len(data[0])
	H := len(data)
	count := 0
	for y := range H {
		for x := range W {
			if data[y][x] != '#' {
				continue
			}
			for d := 1; d < min(W-x,H-y); d++ {
				if data[y+d][x] == '#' && data[y][x+d] == '#' && data[y+d][x+d] == '#' {
					count ++
				}
			}
		}
	}
	return count
}

func part2(data []string) int {
    H := len(data)
    W := len(data[0])
    count := 0
    // So, now we can have dx and dy differ.
    for y := range H {
		for x := range W {
            if data[y][x] != '#' {
                continue
			}
			for dy := range H-y {
				for dx := 1; dx < W-x; dx++ {
                    // 2,0:  +2,+1  -1,+2, +1,+3
                    // 4,1:  +1,+3  -3,+1  -1,+4
                    // 2,1:  +4,+2  -2,+4  +2,+6
					dx1 := x+dx
					dy1 := y+dy
					dx2 := x-dy
					dy2 := y+dx
					dx3 := x+dx-dy
					dy3 := y+dx+dy
					if tools.Between(0,dx2,W) && tools.Between(0,dy2,H) &&
						tools.Between(0,dx3,W) && tools.Between(0,dy3,H) &&
						data[dy1][dx1] == '#' && data[dy2][dx2] == '#' && data[dy3][dx3] == '#' {
							count ++
					}
				}
			}
		}
	}
    return count
}

func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)

	data := strings.Split(strings.TrimSpace(input),"\n")

	fmt.Println("Part 1:", part1(data))
	fmt.Println("Part 2:", part2(data))
}
