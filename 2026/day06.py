import os
import sys
import math
import itertools
from collections import defaultdict
from pprint import pprint

day = os.path.splitext(os.path.basename(__file__))[0][:5]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()
data = data.splitlines()

# This is just like the cube from 2021.

size = 0

def build(data):
    connx = defaultdict(list)
    for row in data:
        a,_,rest = row.partition('-')
        a = int(a)
        for b in rest.split(','):
            b = int(b)
            connx[a].append(b)
            connx[b].append(a)
    size = int(math.sqrt(len(connx)))
    lengths = defaultdict(list)
    for k,v in connx.items():
        lengths[len(v)].append(k)
    grid = [[0]*size for _ in range(size)]

    if DEBUG:
        print(connx)
        print(lengths)

    # Do the first row.

    # Place one in the upper left corner.

    grid[0][0] = lengths[2].pop()

    # Find a 3 that connects to this.

    for x in range(1,size-1):
        for v in lengths[3]:
            if v in connx[grid[0][x-1]]:
                grid[0][x] = v
                lengths[3].remove(v)
                break

    # Find a 2 to connect to that.
    for v in lengths[2]:
        if v in connx[grid[0][size-2]]:
            grid[0][size-1] = v
            lengths[2].remove(v)
            break

    # Do the inner rows;

    for y in range(1,size-1):
        # Connect edge row above.
        for v in lengths[3]:
            if v in connx[grid[y-1][0]]:
                grid[y][0] = v
                lengths[3].remove(v)
                break
        # Connect inner to row above.
        for x in range(1,size-1):
            for v in lengths[4]:
                if v in connx[grid[y-1][x]] and v in connx[grid[y][x-1]]:
                    grid[y][x] = v
                    lengths[4].remove(v)
                    break
        # Connect other edge.
        for v in lengths[3]:
            if v in connx[grid[y-1][size-1]]:
                grid[y][size-1] = v
                lengths[3].remove(v)
                break

    # We're not doing the bottom row yet.

    if DEBUG:
        print(grid)
    return grid

def part1(grid):
    return grid[size//2][size//2]

# There are 8 possible flips/rotations.  Aren't there?

# We need one where delta from 1 to 2 is -22, +21

# Flip top to bot is x->x y->size-y-1
# Flip L ro T is x->size-x-1  y->y
# Rotate 90 CW is x-> size-y-1  y->x

def flip_h( points ):
    for k,(x,y) in points.items():
        points[k] = (size-x-1, y)

def flip_v( points ):
    for k,(x,y) in points.items():
        points[k] = (x, size-y-1)

def rot_cw( points ):
    for k,(x,y) in points.items():
        points[k] = (size-y-1, x)

TARGET1 = (47,30)
TARGET2 = (29,59)
TARGET3 = (56,35)

def check( points ):
    p1 = points[1]
    p2 = points[2]
    p3 = points[3]
    if p2[0]-p1[0] != (29-47) or p2[1]-p1[1] != (59-30):
        return False
    if p3[0]-p1[0] != (56-47) or p3[1]-p1[1] != (35-30):
        return False
    return True

def part2(grid):
    points = {}
    for y,row in enumerate(grid):
        for x,col in enumerate(row):
            points[col] = (x,y)

# The light with ID 1 goes at coordinates 47,30.
# The light with ID 2 goes at coordinates 29,59.
# The light with ID 3 goes at coordinates 56,35.

    if DEBUG:
        print(points[1])  # 4 27
        print(points[2])  # 33 9
        print(points[3])  # 9 36
        print(points[2026])
    if not check(points):
        for xlate in (rot_cw, rot_cw, rot_cw, flip_h, rot_cw, rot_cw, rot_cw):
            xlate(points)
            if DEBUG:
                print(points[1])
                print(points[2])
                print(points[3])
                print(points[2026])
            if check(points):
                break

    px = points[2026][0] + 47 - points[1][0]
    py = points[2026][1] + 30 - points[1][1]
    return px,py

grid = build(data)
size = len(grid)
print("Part 1:", part1(grid))
if not TEST:
    print("Part 2:", part2(grid))
