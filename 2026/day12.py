import os 
import sys
import math
import itertools
import heapq
from collections import defaultdict, deque

day = os.path.splitext(os.path.basename(__file__))[0][:5]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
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
##.##"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()

def parse(data):
    goods = {}
    for section in data.split("\n\n\n"):
        chunks =  section.split("\n\n")
        room = chunks[0][6]
        recur = chunks[1].split("\n")
        maze = chunks[2].split("\n")
        goods[room] = (recur, maze)
    return goods

directions = {
    'n':(0,-1),
    'e':(1,0),
    's':(0,1),
    'w':(-1,0)
}

def bfs(grid):
    W = len(grid)
    for y in range(len(grid)):
        if grid[y][0] == '.':
            pt = (0,y)
            break

    queue = [(0,pt)]
    seen = set([pt])
    while queue:
        length,pt = queue.pop(0)
        length += 1
        for dx,dy in directions.values():
            x = pt[0]+dx
            y = pt[1]+dy
            dxy = (x,y)
            if x < 0:
                continue
            if dxy not in seen and grid[y][x] == '.':
                if x == W-1 or y == 0 or y == W-1:
                    return dxy,length
                seen.add( dxy )
                queue.append( (length, dxy) )
    return -1,-1

# Find the shortest distance from the start point to each exit door.

def move(direc, x, y):
    dx,dy = directions[direc]
    return x+dx,y+dy

across = {"n": "s", "e": "w", "s": "n", "w": "e"}

def shortest_paths(tmplt, links, starts):
    width = len(tmplt)
    queue = [(0, x_pos, y_pos, side) for x_pos, y_pos, side in starts]
    heapq.heapify(queue)
    best = {}
    while queue:
        cost, x_pos, y_pos, side = heapq.heappop(queue)
        if (x_pos, y_pos, side) in best:
            continue
        best[(x_pos, y_pos, side)] = cost
        for sides, distance in links[tmplt[y_pos][x_pos]].items():
            if sides[0] == side:
                heapq.heappush(queue, (cost + distance, x_pos, y_pos, sides[1]))
        next_x, next_y = move(side, x_pos, y_pos)
        if next_x in range(width) and next_y in range(width):
            heapq.heappush(queue, (cost + 1, next_x, next_y, across[side]))
    return best

# Find the minimum distance between the doors of each mini maze.

def door_to_door(maze):
    width = len(maze)
    col0 = [row[0] for row in maze]
    coln = [row[-1] for row in maze]
    doors = {
        "n": (maze[0].index("."), 0),
        "s": (maze[-1].index("."), width-1),
        "w": (0, col0.index(".")),
        "e": (width-1, coln.index(".")),
    }

    links = {}
    for sname, start in doors.items():
        distances = {start: 0}
        queue = deque([start])
        while queue:
            pt = queue.popleft()
            for dx,dy in directions.values():
                x = pt[0]+dx
                y = pt[1]+dy
                dxy = (x,y)
                if x not in range(width) or y not in range(width):
                    continue
                if maze[y][x] == "." and dxy not in distances:
                    distances[dxy] = distances[pt] + 1
                    queue.append(dxy)
        for ename, end in doors.items():
            if sname != ename and end in distances:
                links[(sname+ename)] = distances[end]
    return links

# Find the weighted best path from the middle of each edge to the
# middle of each other edge.  Basically the same as door_to_door 
# except we treat every block as a unit.

def phase_to_phase(tmplt, links):
    last = len(tmplt) - 1
    middle = last // 2
    doors = {
        "n": (middle, 0, "n"),
        "e": (last, middle, "e"),
        "s": (middle, last, "s"),
        "w": (0, middle, "w"),
    }

    result = {}
    for sname, start in doors.items():
        best = shortest_paths(tmplt, links, [start])
        for ename, end in doors.items():
            if sname != ename and end in best:
                result[sname+ename] = best[end]
    return result

def part1(data):
    links = {}
    for name,(_,maze) in data.items():
        links[name] = door_to_door(maze)
    for level in range(8):
        link2 = {}
        for name,(tmplt,_) in data.items():
            link2[name] = phase_to_phase(tmplt, links)
        links = link2

    # That has built all the links.

    workshop = data["T"][0]
    last = len(workshop) - 1
    best = shortest_paths(workshop, links, [(0, y_pos, "w") for y_pos in range(len(workshop))])
    return min(cost for (x_pos, y_pos, side), cost in best.items() if x_pos == last and side == "e")


data = parse(data)
print("Part 1:", part1(data))
