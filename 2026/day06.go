package main

import (
	"fmt"
	"math"
	"slices"

	"aoc/tools"
	_ "embed"
)

var DEBUG bool = false
var TEST bool = false

var test = `
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3`[1:]

//go:embed day06.txt
var live string

type StringSet map[string]bool

var size int
func buildgrid( data [][]int ) [][]int {
	// Map out the connx.

	connx := make(map[int][]int)
	for _,row := range data {
		a := row[0]
		for _,b := range row[1:] {
			connx[a] = append(connx[a], b)
			connx[b] = append(connx[b], a)
		}
	}
	if DEBUG {
		fmt.Println( connx )
	}

	size = int(math.Sqrt(float64(len(connx))))

	// How many in each connection set?

	lengths := make(map[int][]int)
	for k,v := range connx {
		lengths[len(v)] = append(lengths[len(v)], k)
	}
	if DEBUG {
		fmt.Println( lengths )
	}
	
	// Construct a grid.

	grid := make([][]int, size)
	for i := range size {
		grid[i] = make([]int, size)
	}

	// OK, do the top row.  Pick one of the 2's at random.

	grid[0][0] = lengths[2][0]
	lengths[2] = lengths[2][1:]

	// Fill in the rest of the top row with 3s.

	for x := 1; x < size-1; x++ {
		for i,v := range lengths[3] {
			if slices.Contains( connx[grid[x-1][0]], v ) {
				grid[x][0] = v
				slices.Delete( lengths[3], i, i+1 )
				break
			}
		}
	}

	// Fill in the top right corner.

	for i,v := range lengths[2] {
		if slices.Contains( connx[grid[size-2][0]], v ) {
			grid[size-1][0] = v
			slices.Delete( lengths[2], i, i+1 )
			break
		}
	}

	// Do the rest of the rows.

	for y := 1; y < size-1; y++ {
		for i,v := range lengths[3] {
			if slices.Contains( connx[grid[0][y-1]], v ) {
				grid[0][y] = v
				slices.Delete( lengths[3], i, i+1 )
				break
			}
		}

		for x := 1; x < size-1; x++ {
			for i,v := range lengths[4] {
				if slices.Contains( connx[grid[x][y-1]], v ) {
					grid[x][y] = v
					slices.Delete( lengths[4], i, i+1 )
					break
				}
			}
		}

		for i,v := range lengths[3] {
			if slices.Contains( connx[grid[size-1][y-1]], v ) {
				grid[size-1][y] = v
				slices.Delete( lengths[3], i, i+1 )
				break
			}
		}
	}

	// We don't even finish the bottom row.

	return grid
}

// There are 8 possible flips/rotations.  Aren't there?

// We need one where delta from 1 to 2 is -22, +21

// Flip top to bot is x->x y->size-y-1
// Flip L ro T is x->size-x-1  y->y
// Rotate 90 CW is x-> size-y-1  y->x

type Point = tools.Point
type PointMap = map[int]Point

func flip_h( points PointMap ) {
	for k,v := range points {
		points[k] = Point{size-v.X-1, v.Y}
	}
}

func flip_v( points PointMap ) {
	for k,v := range points {
		points[k] = Point{v.X, size-v.Y-1}
	}
}

func rot_cw( points PointMap ) {
	for k,v := range points {
		points[k] = Point{size-v.Y-1, v.X}
	}
}

var TARGET1 = Point{47,30}
var TARGET2 = Point{29,59}
var TARGET3 = Point{56,35}

func check( points PointMap ) bool {
	p1 := points[1]
	p2 := points[2]
	p3 := points[3]
	tgt12 := TARGET2.Sub(TARGET1)
	tgt13 := TARGET3.Sub(TARGET1)
	return p2.Sub(p1) == tgt12 && p3.Sub(p1) == tgt13
}

func part1(grid [][]int) int {
	return grid[size/2][size/2]
}

func part2(grid [][]int) Point {
	points := make(PointMap)
	for y,row := range grid {
		for x,val := range row {
			points[val] = Point{x,y}
		}
	}

	// The light with ID 1 goes at coordinates 47,30.
	// The light with ID 2 goes at coordinates 29,59.
	// The light with ID 3 goes at coordinates 56,35.

	if DEBUG {
		fmt.Println("1:", points[1])
		fmt.Println("2:", points[2])
		fmt.Println("3:", points[3])
		fmt.Println("2026:", points[2026])
	}

	if ! check(points) {
		for _,xlate := range []func(PointMap){ rot_cw, rot_cw, rot_cw, flip_h, rot_cw, rot_cw, rot_cw } {
			xlate(points)
			if DEBUG {
				fmt.Println("1:", points[1])
				fmt.Println("2:", points[2])
				fmt.Println("3:", points[3])
				fmt.Println("2026:", points[2026])
			}
			if check(points) {
				break
			}
		}
	}
	return points[2026].Sub(points[1]).Add(TARGET1)
}

func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)

	grid := buildgrid(tools.GetPosNumbers[int](input))

	fmt.Println("Part 1:", part1(grid))
	if ! TEST {
		pt := part2(grid)
		fmt.Printf("Part 2: (%d, %d)\n", pt.X, pt.Y )
	}
}
