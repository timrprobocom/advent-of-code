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
..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
..........`[1:]

//go:embed day09.txt
var live string

var WIDTH = 0
var HEIGHT = 0

type Point = tools.Point

var testprint = `
F-7
|#|
L-J`[1:]

var cost = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func timecost(data [][]byte) int {
	total := 0
	for y, row := range data {
		for x, c := range row {
			total += (y + 1 + x*1000) * cost[c]
		}
	}
	return total
}

// There are only four directions to consider.

// This is the same as my "feeds" variables, but smarter.

type Neighbor struct {
	direc byte
	delta Point
	feeds string
}

var neighbors = []Neighbor{
	{'T', Point{ 0, -1}, "|F7"},
	{'B', Point{ 0,  1}, "|LJ"},
	{'L', Point{-1, 0},  "-FL"},
	{'R', Point{ 1, 0},  "-J7"},
}

var shapes = map[string]byte{
	"TB": '|',
	"LR": '-',
	"TL": 'J',
	"TR": 'L',
	"BR": 'F',
	"BL": '7',
}

var directions = []Point{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}


var pipes = map[byte][2]Point{
	'|': [2]Point{{0, -1}, {0, 1}},
	'-': [2]Point{{-1, 0}, {1, 0}},
	'F': [2]Point{{0, 1}, {1, 0}},
	'7': [2]Point{{0, 1}, {-1, 0}},
	'L': [2]Point{{0, -1}, {1, 0}},
	'J': [2]Point{{0, -1}, {-1, 0}},
}

func printgrid(grid [][]byte) {
	for _, row := range grid {
		fmt.Println(string(row))
	}
	fmt.Println()
}

func part1(grid [][]byte) int {
	if DEBUG {
		printgrid(grid)
	}

	// Construct a list of empty spots.

	possible := []Point{}
	for y := range WIDTH {
		for x := range HEIGHT {
			if grid[y][x] == '.' {
				possible = append(possible, Point{x, y})
			}
		}
	}

	for true {
		nextpos := []Point{}

		// For each open cell.

		for _, pt := range possible {
			required := []byte{}
			blocked := make(map[byte]bool)

			// Count up the feeds and blocks.

			for _, neighbor := range neighbors {

				dxy := pt.Add(neighbor.delta)

				var c byte
				if !tools.Between(0, dxy.X, WIDTH) || !tools.Between(0, dxy.Y, HEIGHT) {
					c = '#'
				} else {
					c = grid[dxy.Y][dxy.X]
				}
				if strings.Contains(neighbor.feeds, string(c)) {
					required = append(required, neighbor.direc)
				} else if c != '.' {
					blocked[neighbor.direc] = true
				}
			}

			// If there are exactly two feeds in, connect them.
			// If there are exactly two blocks, connect the other two.
			// Otherwise, leave it for next time.

			if len(required) == 2 {
				grid[pt.Y][pt.X] = shapes[string(required)]

			} else if len(blocked) == 2 {
				nxt := []byte{}
				for _, neighbor := range neighbors {
					if !blocked[neighbor.direc] {
						nxt = append(nxt, neighbor.direc)
					}
				}
				grid[pt.Y][pt.X] = shapes[string(nxt)]

			} else {
				nextpos = append(nextpos, pt)
			}
		}

		if len(nextpos) == len(possible) {
			// There are no more.
			break
		}

		possible = nextpos
	}

	if DEBUG {
		printgrid(grid)
	}

	return timecost(grid)
}

func remove[T comparable](s []T, val T) []T {
	i := slices.Index(s, val)
	if i < 0 {
		return s
	}
	return slices.Delete(s, i, i+1)
}

func part2(grid [][]byte) int {

	// Find all the unblocked cells.

	cells := make(map[Point]bool)
	for y := range HEIGHT {
		for x := range WIDTH {
			if grid[y][x] != '#' {
				cells[Point{x, y}] = true
			}
		}
	}

	// Total number of cells to fix.

	n := len(cells)

	// Enumerate the open cells surrounding each cell.

	allowed := make(map[Point][]Point)
	for pt := range cells {
		for _, delta := range directions {
			dxy := pt.Add(delta)
			if cells[dxy] {
				allowed[pt] = append(allowed[pt], dxy)
			}
		}
	}

	// Enumerate the required connections for each cell.
	// Each path tracks its opposite endpoint and length.
	// Initially, every tile is a path of length one.

	forced := make(map[Point]map[Point]bool)
	end := make(map[Point]Point)
	size := make(map[Point]int)
	for p := range cells {
		forced[p] = make(map[Point]bool)
		end[p] = p
		size[p] = 1
	}

	todo := tools.Keys(cells)

	// Forbid a connection from p to q.

	forbid := func(p, q Point) {
		if len(allowed[q]) > 0 {
			allowed[p] = remove(allowed[p], q)
			allowed[q] = remove(allowed[q], p)

			todo = append(todo, p)
			todo = append(todo, q)
		}
	}

	// Force a connection between p and q.

	force := func(p, q Point) {
		if forced[p][q] {
			return
		}

		a := end[p]
		b := end[q]

		if a != q {
			// Merge the two paths.
			s := size[p] + size[q]
			end[a] = b
			end[b] = a
			size[a] = s
			size[b] = s
		}

		forced[p][q] = true
		forced[q][p] = true

		todo = append(todo, p)
		todo = append(todo, q)

		if a != q && size[a] < n {
			if slices.Contains(allowed[a], b) && !forced[a][b] {
				forbid(a, b)
			}
		}
	}

	// Do one run through of the grid.  One is enough.

	for p, _ := range cells {

		// If a cell is connecting two neighbors, force the
		// connection.

		if sides, ok := pipes[grid[p.Y][p.X]]; ok {
			p1 := p.Add(sides[0])
			p2 := p.Add(sides[1])
			force(p, p1)
			force(p, p2)
			for _, q := range allowed[p] {
				if q != p1 && q != p2 {
					forbid(p, q)
				}
			}
		}
	}

	for len(todo) > 0 {
		p := todo[0]
		todo = todo[1:]

		if len(forced[p]) == 2 {
			for _, q := range allowed[p] {
				if !forced[p][q] {
					forbid(p, q)
				}
			}
		} else if len(allowed[p]) == 2 {
			for _, q := range allowed[p] {
				if !forced[p][q] {
					force(p, q)
				}
			}
		}
	}

	// Map deltas to characters.
	//
	// Convert the forced connections from deltas back into trace characters.

	for pt := range cells {
		if len(forced[pt]) == 2 {
			qpts := tools.Keys(forced[pt])
			dq1 := qpts[0].Sub(pt)
			dq2 := qpts[1].Sub(pt)
			for k, v := range pipes {
				if (v[0] == dq1 && v[1] == dq2) || (v[0] == dq2 && v[1] == dq1) {
					grid[pt.Y][pt.X] = k
					break
				}
			}
		}
	}

	return timecost(grid)
}

func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)
	data := strings.Split(input, "\n")
	HEIGHT = len(data)
	WIDTH = len(data[0])

	grid := make([][]byte, HEIGHT)
	for y, row := range data {
		grid[y] = []byte(row)
	}

	if TEST {
		t := [][]byte{}
		for _, row := range strings.Split(testprint, "\n") {
			t = append(t, []byte(row))
		}
		fmt.Println("cost:", timecost(t), "(50104)")
	}

	fmt.Println("Part 1:", part1(grid))
	fmt.Println("Part 2:", part2(grid))
}
