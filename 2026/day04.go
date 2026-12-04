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
rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`[1:]

var test2 = `
rro??
?g
?g???
??r?????
??g?
??
yy?v?o
???v
b?g??
?y??v?or
????r?o
??
?????
?r??v?r`[1:]

//go:embed day04.txt
var live string

func onerow(row string) string {
	must := []byte{}
	for clen := 1; clen <= len(row); clen++ {
		must = tools.Repeat( byte('?'), clen )
		fail := false
		for i := range len(row) {
			c := row[i]
			ix := i % clen
			if c != '?' {
				if must[ix] == '?' {
					must[ix] = c
				} else if must[ix] != c {
					fail = true
					break
				}
			}
		}
		if ! fail {
			break
		}
	}
	return strings.ReplaceAll(string(must),"?","r")
}
	

func part1(data []string) int {
	sum := 0
	for _,row := range data {
		sum += len(onerow(row))
	}
	return sum
}

func part2(data []string) int {
	row := strings.Join(data, "")
    return len(onerow(row))
}

func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)

	data := strings.Split(strings.TrimSpace(input),"\n")

	fmt.Println("Part 1:", part1(data))
	fmt.Println("Part 2:", part2(data))
}
