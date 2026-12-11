package main

import (
	"fmt"
	"slices"
	"strings"

	"aoc/tools"
	_ "embed"
)

var DEBUG bool = false
var TEST bool = false

var test = `
acc = acc + 48 if acc < 460
acc = 1538 - acc
acc = 2109 - acc if acc > 1055
acc = acc + 513
acc = acc + -8 if acc > 1554
acc = 3937 - acc
acc = 4773 - acc if acc > 2385
acc = acc + 1 if acc > 2380
acc = 4765 - acc if acc < 2382
acc = acc + -1 if acc < 2384
acc = 4769 - acc if acc < 2385
acc = acc + -359`[1:]

//go:embed day11.txt
var live string

var atoi = tools.StrToInt

func run( code []string, acc int ) int {
    for _, line := range code {
        words := strings.Fields(line)
        if len(words) > 5 {
            val := atoi(words[8])
            if words[7] == ">" && acc <= val {
                continue
			}
            if words[7] == "<" && acc >= val {
                continue
			}
		}
        if words[2] == "acc" {
            acc += atoi(words[4])
        } else {
            acc = atoi(words[2]) - acc
		}
	}
    return acc
}

func part1( code []string ) int {
    return run(code, 2026)
}


// For part 2, we have to run the program backwards to figure out
// the input ranges.
//
// Start with the range [2026,2026]
// The +/- commands tweak the range directly.

// This returns either 1 or 2 ranges.

func backwards( line string, rng []int ) [][]int {
    words := strings.Fields(line)
	start := rng[0]
	end := rng[1]
	start2 := 0
	end2 := 0

    if words[3] == "+" {
        val := atoi(words[4])
        start2 = start - val
        end2 = end - val
    } else {
        val := atoi(words[2])
        start2 = val - end
        end2 = val - start
	}

    // For a non-conditional, we just return the modified range.

	output := [][]int{}
    if len(words) > 5 {
        // Conditional.  We end up with two ranges, based in the input
        // range (if false) and the computed range (if true)
        val := atoi(words[8])
        if words[7] == "<" {
            start = max(val, start)
            end2 = min(val-1, end2)
        } else if words[7] == ">" {
            end = min(val, end)
            start2 = max(val+1, start2)
		}

        if start <= end {
			output = append( output, []int{start,end} )
		}
	}

    if start2 <= end2 {
		output = append( output, []int{start2,end2} )
	}
    return output
}

func backwards_multiple( line string, ranges [][]int ) [][]int {

    // For each range in the ranges, run the instruction in reverse and track the results.

	out := [][]int{}
    for _,rng := range ranges {
		out = append( out, backwards(line,rng)... )
	}
	slices.SortFunc(out, func(a,b []int) int { return a[0]-b[0] } )

    // Consolidate any overlapping ranges.

    output := [][]int{ out[0] }
	for _,rng := range out[1:] {
        if rng[0] <= output[len(output)-1][1]+1 {
            output[len(output)-1][1] = max(output[len(output)-1][1],rng[1])
		} else {
            output = append(output, rng)
		}
	}
    return output
}

func part2( code []string ) int {
    ranges := [][]int{ {2026,2026} }
	slices.Reverse(code)
	for _,line := range code {
        if DEBUG {
			fmt.Println(line)
		}
        ranges = backwards_multiple(line, ranges)
        if DEBUG {
            fmt.Println(len(ranges))
		}
	}

    if DEBUG {
        fmt.Println(ranges)
	}

    total := 0
	for _,rng := range ranges {
		total += rng[1] - rng[0] + 1
	}
    return total
}


func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)
	data := strings.Split(input, "\n")

	fmt.Println("Part 1:", part1(data))
	fmt.Println("Part 2:", part2(data))
}

