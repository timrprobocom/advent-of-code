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

def part1(data):
    H = len(data)
    W = len(data[0])
    count = 0
    for y in range(H):
        for x in range(W):
            if data[y][x] != '#':
                continue
            for d in range(1,min(W-x,H-y)):
                print(x,y,d)
                if data[y+d][x] == '#' and data[y][x+d] == '#' and data[y+d][x+d] == '#':
                    count += 1
    return count

def part2(data):
    H = len(data)
    W = len(data[0])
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
                    if dx2 in range(W) and dy2 in range(H) and dx3 in range(W) and dy3 in range(H):
                        if data[dy1][dx1] == '#' and data[dy2][dx2] == '#' and data[dy3][dx3] == '#':
                            count += 1
    return count
    
print("Part 1:", part1(data))
print("Part 2:", part2(data))
