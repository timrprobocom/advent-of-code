import os
import sys

day = os.path.splitext(os.path.basename(__file__))[0]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
#...#..
.......
..#...#
.......
#...#..
.......
..#...#"""

test = """\
..#....
....#..
.#....#
...#...
#....#.
..#....
....#.."""

test = """\
#######
#######
#######
#######
#######
#######
#######"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()
data = data.splitlines()

def translate(data):
    grid = set()
    for y,row in enumerate(data):
        for x,c in enumerate(row):
            if c == '#':
                grid.add((x,y))
    return grid

def check(x,y):
    return (x,y) in grid
    # That ^^ is about 3x faster than this vv.
    return x in range(W) and y in range(H) and data[y][x] == '#'

def part1():
    count = 0
    for y in range(H):
        for x in range(W):
            if check(x,y):
                for d in range(1,min(W-x,H-y)):
                    count += check(x,y+d) and check(x+d,y) and check(x+d,y+d)
    return count

def part2():
    count = 0
    # So, now we can have dx and dy differ.
    for y in range(H):
        for x in range(W):
            if data[y][x] != '#':
                continue
            for dy in range(0, H-y):
                for dx in range(1, W-x):
                    # 2,0:  +2,+1  -1,+2, +1,+3
                    # 4,1:  +1,+3  -3,+1  -1,+4
                    # 2,1:  +4,+2  -2,+4  +2,+6
                    dx1, dy1 = x+dx, y+dy
                    dx2, dy2 = x-dy, y+dx
                    dx3, dy3 = x+dx-dy, y+dx+dy
                    count += check(dx1,dy1) and check(dx2,dy2) and check(dx3,dy3)
    return count
    
W = len(data[0])
H = len(data)
grid = translate(data)
print("Part 1:", part1())
print("Part 2:", part2())
