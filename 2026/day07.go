package main

import (
	"fmt"
	"math/cmplx"
	"strings"

	"aoc/tools"
	_ "embed"
)

var DEBUG bool = false
var TEST bool = false

var test = `
A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B`[1:]

//go:embed day07.txt
var live string

type Grid = map[string]map[string]complex128

// We construct a gaussian of linear equations, using complex
// numbers to store the X,Y coordinates.  We then solve it
// using Gaussian elimination.

func makec(s string) complex128 {
	parts := strings.Split(s, ",")
	return complex(float64(tools.StrToInt(parts[0])),float64(tools.StrToInt(parts[1])))
}

// Gaussian elimination.

var epsilon = 1e-9

func nonzero( v complex128 ) bool {
	return cmplx.Abs(v) > epsilon
}

func elim( a map[string]complex128, b map[string]complex128, p string ) {
    f := a[p]
    if nonzero(f) {
        for k := range b {
            a[k] -= f * b[k]
		}
	}
}

func gaussian(data []string) Grid {
    rows := make(Grid)

    for _,line := range data {
        // Convert each line into an equation.  Remember this.

		parts := strings.Fields(line)
		row := make(map[string]complex128)
		if parts[2] == "at" {
			row[parts[0]] = 1
			row[""] = makec(parts[3])
		} else if parts[3] == "from" {
			row[parts[0]] = 1
			row[parts[4]] = -1
			row[""] = makec(parts[2])
		} else if parts[2] == "between" {
			row[parts[0]] = 2
			row[parts[3]] = -1
			row[parts[5]] = -1
			row[""] = 0i
		}

        // Reduce.

        for p, pr := range rows {
            elim(row, pr, p)
		}

        // Pick the first match to reduce again.
		p := ""
		for k,v := range row {
			if len(k) > 0 && nonzero(v) {
				p = k
				break
			}
		}
        if len(p) > 0 {
            c := row[p]
            for k := range row {
                row[k] /= c
			}
            for _,o := range rows {
                elim(o, row, p)
			}
            rows[p] = row
		}
	}
    return rows
}

func part1(rows Grid, look string) (int,int) {
    pt := rows[look][""]
	return int(real(pt)),int(imag(pt))
}

func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)

	rows := gaussian(strings.Split(strings.TrimSpace(input), "\n"))

	p1,p2 := part1(rows, "SHOVEL")
	fmt.Printf("Part 1: (%d, %d)\n", p1, p2 )
	if ! TEST {
		p1,p2 = part1(rows, "X")
		fmt.Printf("Part 2: (%d, %d)\n", p1, p2 )
	}
}

