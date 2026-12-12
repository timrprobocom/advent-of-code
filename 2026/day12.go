package main

import (
	"fmt"
	"math"
	"strings"

	"aoc/tools"
	pq "gopkg.in/dnaeon/go-priorityqueue.v1"
	_ "embed"
)

var DEBUG bool = false
var TEST bool = false

var test = `
Room "T":

92tt9
2929t
TTt2T
ttt29
99t9t

##.##
##..#
..#..
#...#
##.##


Room "t":

t9tt9
9t2tt
t9t9t
tt22t
9tt29

##.##
##..#
..#..
#..##
##.##


Room "9":

92229
ttt9t
t2ttt
t9t29
9tt9t

##.##
###.#
..#..
#.###
##.##


Room "2":

92299
222t2
222t2
9t222
29229

##.##
#..##
..#..
##..#
##.##`[1:]

//go:embed day12.txt
var live string

var atoi = tools.StrToInt

type Point = tools.Point

var directions = map[byte]Point {
    'n':{0,-1},
    'e':{1,0},
    's':{0,1},
    'w':{-1,0},
}

var across = map[byte]byte {
	'n': 's', 'e': 'w', 's': 'n', 'w': 'e',
}

type Grid struct {
	recur	[]string
	maze	[]string
}

func parse( data string ) map[byte]Grid {
	grids := make(map[byte]Grid)
	for _,section := range strings.Split(data, "\n\n\n") {
		var grid Grid
        chunks := strings.Split(section, "\n\n")
        room := chunks[0][6]
        grid.recur = strings.Split(chunks[1], "\n")
        grid.maze = strings.Split(chunks[2], "\n")
		grids[room] = grid
	}
    return grids
}


// Find shortest path through a maze.

func bfs( grid []string ) (Point, int) {
    W := len(grid)
	var pt Point
    for y := range W {
        if grid[y][0] == '.' {
            pt = Point{0,y}
            break
		}
	}

    type QueueItem struct {
		dist	int
		pt   	 Point
	}

    queue := []QueueItem{{0,pt}}
	seen := make(map[Point]bool)
	seen[pt] = true
	for len(queue) > 0 {
		qi := queue[0]
		queue = queue[1:]
		length := qi.dist + 1
		pt := qi.pt
		for _,d := range directions {
			dxy := pt.Add( d )
            if dxy.X < 0 {
                continue
			}
			if ! seen[dxy] && grid[dxy.Y][dxy.X] == '.' {
				if dxy.X == W-1 || dxy.Y == 0 || dxy.Y == W-1 {
                    return dxy,length
				}
				seen[dxy] = true
				queue = append( queue, QueueItem{length, dxy} )
			}
		}
	}
    return Point{-1,-1},-1
}

func move( direc byte, pt Point ) Point {
	return pt.Add(directions[direc])
}

// Find the shortest distance from the start point to each exit door.

type Starting struct {
	pt	Point
	side byte
}

func shortest_paths( tmplt []string, links map[byte]map[string]int, starts []Starting ) map[Starting]int {
    width := len(tmplt)

	queue := pq.New[Starting,int64](pq.MinHeap)
	for _,s := range starts {
		queue.Put( s, 0 )
	}

	best := make(map[Starting]int)
	for ! queue.IsEmpty() {
		qi := queue.Get()
		ptfrom := qi.Value
		cost := qi.Priority

		if _,ok := best[ptfrom]; ok {
            continue
		}
        best[ptfrom] = int(cost)
        for sides, distance := range links[tmplt[ptfrom.pt.Y][ptfrom.pt.X]] {
            if sides[0] == ptfrom.side {
				queue.Put( Starting{ptfrom.pt, sides[1]}, cost+int64(distance) )
			}
		}
		next := move( ptfrom.side, ptfrom.pt )
		if tools.Between( 0, next.X, width) && tools.Between( 0, next.Y, width ) {
            queue.Put( Starting{next, across[ptfrom.side]}, cost+1 )
		}
	}
    return best
}

func mkstr( a, b byte ) string {
	return string([]byte{a,b})
}

// Find the minimum distance between all door pairs of each mini maze.

func door_to_door( maze []string ) map[string]int {
    width := len(maze)
	col0 := ""
	coln := ""
	for _,row := range maze {
		col0 += string(row[0])
		coln += string(row[width-1])
	}
    doors := map[byte]Point {
        'n': Point{strings.Index(maze[0],"."), 0},
        's': Point{strings.Index(maze[width-1],"."), width-1},
        'w': Point{0, strings.Index(col0,".")},
        'e': Point{width-1, strings.Index(coln,".")},
    }

    links := make(map[string]int)
    for sname, start := range doors {
		distances := make(map[Point]int)
		distances[start] = 0
		queue := tools.Stack[Point]{}
		queue.Push( start )
		for ! queue.IsEmpty() {
			pt,_ := queue.PopFront()
			for _,d := range directions {
				dxy := pt.Add(d)
				if ! tools.Between(0, dxy.X, width) || ! tools.Between(0, dxy.Y, width) {
                    continue
				}
				_,ok := distances[dxy]
				if maze[dxy.Y][dxy.X] == '.' && ! ok {
                    distances[dxy] = distances[pt] + 1
                    queue.Push(dxy)
				}
			}
		}
        for ename, end := range doors {
			dist,ok := distances[end]
            if sname != ename && ok  {
                links[mkstr(sname,ename)] = dist
			}
		}
	}
    return links
}


// Find the weighted best path from the middle of each edge to the
// middle of each other edge.  Basically the same as door_to_door 
// except we treat every block as a unit.

func phase_to_phase( tmplt []string, links map[byte]map[string]int ) map[string]int {
    last := len(tmplt) - 1
    middle := last / 2
    doors := map[byte]Starting {
        'n': Starting{Point{middle, 0}, 'n'},
        'e': Starting{Point{last, middle}, 'e'},
        's': Starting{Point{middle, last}, 's'},
        'w': Starting{Point{0, middle}, 'w'},
    }

    result := make(map[string]int)
    for sname, start := range doors {
        best := shortest_paths(tmplt, links, []Starting{start})
        for ename, end := range doors {
			bbb,ok := best[end]
            if sname != ename && ok {
                result[mkstr(sname,ename)] = bbb
			}
		}
	}
    return result
}


func part1( data map[byte]Grid ) int {
    links := make(map[byte]map[string]int)
	for name,grid := range data {
        links[name] = door_to_door(grid.maze)
	}
    for range 8 {
        link2 := make(map[byte]map[string]int)
		for name, grid := range data {
            link2[name] = phase_to_phase(grid.recur, links)
		}
        links = link2
	}

    // That has built all the links.

    workshop := data['T'].recur
    last := len(workshop) - 1
	starts := []Starting{}
	for y := range len(workshop) {
		starts = append(starts, Starting{Point{0,y},'w'})
	}
    best := shortest_paths(workshop, links, starts)

	out := math.MaxInt
	for end,cost := range best {
		if end.pt.X == last && end.side == 'e' {
			out = min(out, cost)
		}
	}
	return out
}



func main() {
	var input string
	TEST, DEBUG, input = tools.Setup(test, live)
	data := parse(input)

	fmt.Println("Part 1:", part1(data))
}

