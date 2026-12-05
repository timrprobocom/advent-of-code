package main

import (
	"fmt"
	"strconv"
	"strings"

	"aoc/tools"
	_ "embed"
)

var DEBUG bool = false
var TEST bool = false

var test = `
[9] [*9] [/2] [1->9] [oct] [bksp]`[1:]

//go:embed day05.txt
var live string

type StringSet map[string]bool 

func ival(c byte) int64 {
	return int64(c-'0')
}

func execute( acc string, btn string ) string {
	btn = btn[1:len(btn)-1]
	out := ""
	if len(btn) == 1 {
        if acc == "0" {
            out = btn
        } else {
            out = acc + btn
		}
    } else if btn == "bksp" {
        if len(acc) > 1 {
            out = acc[:len(acc)-1]
        } else {
            out = "0"
		}
    } else if btn == "oct" {
	    out = strconv.FormatInt(tools.StrToInt64(acc),8)
    } else if btn[0] == '*' {
        out = strconv.FormatInt(tools.StrToInt64(acc) * ival(btn[1]), 10)
    } else if btn[0] == '/' {
        out = strconv.FormatInt(tools.StrToInt64(acc) / ival(btn[1]), 10)
    } else if btn[1:3] == "->" {
        out = strings.ReplaceAll(acc, btn[0:1], btn[3:4])
	} else {
		fmt.Println("WHAT???", btn)
	}
	if len(out) >= 5 {
		return acc
	}
	return out
}

func cycle( acc string, data []string ) StringSet {
    keep := make(StringSet)
	for _,btn := range data {
        res := execute(acc, btn)
        keep[res] = true
	}
    return keep
}

// It only takes 11 cycles for my input, 15 for the test input.

func doall( data [] string, n int ) StringSet {
	keep := make(StringSet)
	last := make(StringSet)
	keep["0"] = true
	last["0"] = true
    for range n {
        nxt := make(StringSet)
        for val := range last {
			for item := range cycle( val, data ) {
				nxt[item] = true
			}
		}
        if len(nxt) == len(last) {
            break
		}
        last = nxt
		for item := range(last) {
			keep[item] = true
		}
	}
    return keep
}
            
func part1(data []string) int {
	many := doall(data, 3)
	sum := 0
	for v := range many {
		sum += tools.StrToInt(v)
	}
	return sum
}

func part2(data []string) int {
	many := doall(data, 100)
	sum := 0
	for v := range many {
		sum += tools.StrToInt(v)
	}
	return sum
}

func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)

	data := strings.Fields(strings.TrimSpace(input))

	fmt.Println("Part 1:", part1(data))
	fmt.Println("Part 2:", part2(data))
}
