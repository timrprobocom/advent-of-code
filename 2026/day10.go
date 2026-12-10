package main

import (
	"fmt"
	"strings"

	"aoc/tools"
	pq "gopkg.in/dnaeon/go-priorityqueue.v1"
	_ "embed"
)

var DEBUG bool = false
var TEST bool = false

var test = `
###################
#@#...#@....#@....#
#.#.#.#.###.#.#####
#...#.#.#.#.#.#...#
#.#####.#.#.#.#.#.#
#....S#...#S#...#S#
###################

#########################
#@..#.#@....#@..#.#@....#
#.###.#.#####.#.#.#####.#
#.....#.#...#.#.#.#.#...#
#####.#.#.###.###.#.#.###
#....S#....S#....S#....S#
#########################

#########################
#@..#...#@....#.#@......#
#.#.#.#.#.#####.#.#.#####
#.#...#.#.#.....#.#.....#
#.#######.#.###.#.#####.#
#...#...#.#...#.#.#...#.#
#.#.#.###.###.#.#.###.#.#
#.#....S#.....#S#...#..S#
#########################`[1:]

//go:embed day10.txt
var live string

// Convert the string into global information, include
// the list of bots, the set of targets, and the set of
// walls. 

type Point = tools.Point

type Grid struct {
	bots 	map[Point]bool
	tgts 	map[Point]bool
	walls 	map[Point]bool
	distance	map[Point]int
}

type Grids []*Grid

var directions = []Point{{0,1},{1,0},{0,-1},{-1,0}}

func parse( data string ) *Grid {
	grid := Grid{}
	grid.bots = make(map[Point]bool)
	grid.tgts = make(map[Point]bool)
	grid.walls = make(map[Point]bool)
	grid.distance = make(map[Point]int)
	for y,row := range strings.Split(data,"\n") {
		for x,col := range row {
			if col == '@' {
				grid.bots[Point{x,y}] = true
			} else if col == 'S' {
				grid.tgts[Point{x,y}] = true
			} else if col == '#' {
				grid.walls[Point{x,y}] = true
			}
		}
	}
	return &grid
}


// Compute distance from the shelter back to its bot.  We use this
// with a priority queue to prioritize the final BFS.

func (grid *Grid) compute_distances() {

	type QueueItem struct {
		pt		Point
		length	int
	}

	for tgt := range grid.tgts {
		queue := []QueueItem{{tgt,0}}
		grid.distance[tgt] = 0

		for len(queue) > 0 {
			qi := queue[0]
			queue = queue[1:]

			for _,d := range directions {
				pt := qi.pt.Add(d)
				_,ok := grid.distance[pt]
				if !ok && !grid.walls[pt] {
					grid.distance[pt] = qi.length+1
					queue = append( queue, QueueItem{pt, qi.length+1} )
				}
			}
		}
	}
}

func (grid *Grid) get_score(bots string) int64 {
	maxx := 0
	for i := 0; i < len(bots); i += 2 {
		maxx = max( maxx, grid.distance[Point{int(bots[i]-32),int(bots[i+1]-32)}   ] )
	}
	return int64(maxx)
}

func (grid *Grid) step( bot string, d Point ) string {
	newbot := []byte(bot)
	for i := 0; i < len(bot); i += 2 {
		b1 := int(bot[i]) + d.X;
		b2 := int(bot[i+1]) + d.Y;
		if ! grid.walls[Point{b1-32,b2-32}] {
			newbot[i] = byte(b1)
			newbot[i+1] = byte(b2)
		}
	}
	return string(newbot)
}

func makekey( bots map[Point]bool ) string {
	var sb strings.Builder
	for pt := range bots {
		sb.WriteByte( byte(pt.X)+32 )
		sb.WriteByte( byte(pt.Y)+32 )
	}
	return sb.String()
}

func getbots( key string ) []Point {
	pts := []Point{}
	for i := 0; i < len(key); i += 2 {
		pts = append( pts, Point{int(key[i])-32, int(key[i+1])-32} )
	}
	return pts
}

// This is a Dijkstra bfs.
// Now, the state is all three bot positions.

func bfsall( grid *Grid ) int {

	// This position's score is the largest distance remaining.

    type QueueItem struct {
		score		int64
		botkey		string
	}

	tbots := makekey(grid.bots)

	dst := make(map[string]int)
	dst[tbots] = 0

	fscore := make(map[string]int64)
	fscore[tbots] = grid.get_score(tbots)

    dijk_q := pq.New[QueueItem, int64](pq.MinHeap)
	dijk_q.Put( QueueItem{fscore[tbots], tbots}, fscore[tbots] )

	for !dijk_q.IsEmpty() {
        item := dijk_q.Get()
		qi := item.Value
		pri := item.Priority
		if DEBUG {
			fmt.Println(pri, ":", qi.score, getbots(qi.botkey))
		}

		// If this is not better than the best path so far, skip it.
		if pri > fscore[qi.botkey] {
			continue
		}

		// If all bots are at distance zero, winner.
		if qi.score == 0 {
			return int(pri)
		}

		for _,d := range directions {
			nextkey := grid.step(qi.botkey, d)
			lastdist,ok := dst[nextkey]
			if ! ok || lastdist > dst[qi.botkey]+1 {
				dst[nextkey] = dst[qi.botkey] + 1
				cur_hscore := grid.get_score(nextkey)
				fscore[nextkey] = int64(dst[nextkey]) + cur_hscore
				dijk_q.Put( QueueItem{cur_hscore, nextkey}, fscore[nextkey] )
			}
		}
	}

	return -1
}

func part1( grids Grids ) int {
	total := 1
	for _, grid := range grids {
		sum := 0
		for bot := range grid.bots {
			sum += grid.distance[bot]
		}
		total *= sum
	}
	return total
}


func part2( grids Grids ) int {
    total := 1
    for _,grid := range grids {
        t := bfsall( grid )
        if DEBUG {
            fmt.Println("---", t)
		}
        total *= t
	}
    return total
}


func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)

    var grids []*Grid
	for _,chunk := range strings.Split(input,"\n\n") {
		grids = append(grids, parse(chunk))
	}

	for _,grid := range grids {
		grid.compute_distances()
	}

	fmt.Println("Part 1:", part1(grids))
	fmt.Println("Part 2:", part2(grids))
}

