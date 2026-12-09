import os 
import sys
import math
import itertools
from collections import deque

day = os.path.splitext(os.path.basename(__file__))[0][:5]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
..........
.|.F..|...
..|....-..
...L.F-..J
L...#...-.
.....-...|
..7#L..|..
|.........
..||..-.-.
.........."""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()
data = data.splitlines()
WIDTH = len(data[0])
HEIGHT = len(data)

testprint = """\
F-7
|#|
L-J""".splitlines()

cost = {
    '|': 2,
    '-': 3,
    'F': 5,
    '7': 7,
    'L': 11,
    'J': 13,
}

def timecost(data):
    total = 0
    for y,row in enumerate(data):
        for x,col in enumerate(row):
            total += (y + 1 + x * 1000) * cost.get(col,0)
    return total

# There are only four directions to consider.

# This is the same as my "feeds" variables, but smarter.

neighbors = [
    ("T",  0, -1, "|F7"),
    ("B",  0,  1, "|LJ"),
    ("L", -1,  0, "-FL"),
    ("R",  1,  0, "-J7"),
]

shapes = {
    "TB": "|",
    "LR": "-",
    "TL": "J",
    "TR": "L",
    "BR": "F",
    "BL": "7",
}

def printgrid( grid ):
    for row in grid:
        print(''.join(row))
    print()

def part1( grid ):
    if DEBUG:
        printgrid(grid)

    # Construct a list of empty spots.

    possible = []
    for y in range(WIDTH):
        for x in range(HEIGHT):
            if grid[y][x] == '.':
                possible.append( (x,y) )

    while True:
        nextpos = []

        for x,y in possible:
            required = ""
            blocked = ""

            # Count up the feeds and blocks.

            for d, dx, dy, connx in neighbors:
                if x+dx not in range(WIDTH) or y+dy not in range(HEIGHT):
                    c = '#'
                else:
                    c = grid[y+dy][x+dx]
                if c in connx:
                    required += d
                elif c != '.':
                    blocked += d

            # If there are exactly two feeds in, connect them.

            if len(required) == 2:
                grid[y][x] = shapes[required]

            # If there are exactly two blocks, connect the other two.
            elif len(blocked) == 2:
                nxt = ''
                for c,_,_,_ in neighbors:
                    if c not in blocked:
                        nxt += c
                grid[y][x] = shapes[nxt]

            # Otherwise, leave it for next time.
            else:
                nextpos.append((x, y))

        if len(nextpos) == len(possible):
            break
        possible = nextpos

    if DEBUG:
        printgrid(grid)

    return timecost(grid)

directions = ((0, 1), (0, -1), (1, 0), (-1, 0))

pipes = {
    "|": ((0, -1), (0, 1)),
    "-": ((-1, 0), (1, 0)),
    "F": ((0, 1), (1, 0)),
    "7": ((0, 1), (-1, 0)),
    "L": ((0, -1), (1, 0)),
    "J": ((0, -1), (-1, 0)),
}

def part2(grid):

    # Find all the non-blocked cells.

    cells = {
        (x, y)
        for x in range(WIDTH)
        for y in range(HEIGHT)
        if grid[y][x] != "#"
    }

    n = len(cells)

    # Enumerate allowed connections for each cell.

    allowed = {}
    for x, y in cells:
        allowed[x, y] = {
            (x + dx, y + dy)
            for dx, dy in directions
            if (x + dx, y + dy) in cells
        }

    # Enumerate required connections for each cell.

    forced = {p: set() for p in cells}

    # Each path tracks its opposite endpoint and length.
    # Initially, every tile is a path of length one.

    end = {p: p for p in cells}
    size = {p: 1 for p in cells}

    todo = deque(cells)
    trail = []

    # Forbid a connection from p to q.

    def forbid(p, q):
        if q in allowed[p]:
            allowed[p].remove(q)
            allowed[q].remove(p)

            trail.append(("off", p, q))
            todo.extend((p, q))

    # Force a connection between p and q.

    def force(p, q):
        if q in forced[p]:
            return

        a, b = end[p], end[q]

        if a != q:
            # Merge the two paths.
            s, t = size[p], size[q]

            trail.append(("merge", a, b, p, q, s, t))

            end[a], end[b] = b, a
            size[a] = size[b] = s + t

        forced[p].add(q)
        forced[q].add(p)

        trail.append(("on", p, q))
        todo.extend((p, q))

        if a != q and size[a] < n:
            if b in allowed[a] and b not in forced[a]:
                forbid(a, b)

    def propagate(todo):
        while todo:
            p = todo.popleft()

            if len(forced[p]) == 2:
                for q in allowed[p] - forced[p]:
                    forbid(p, q)

            elif len(allowed[p]) == 2:
                for q in allowed[p] - forced[p]:
                    force(p, q)

    # This is a very clever backtrack/undo scheme.
    # I didn't think of this.

    def rollback(mark):
        todo.clear()

        while len(trail) > mark:
            action, *args = trail.pop()

            if action == "on":
                p, q = args
                forced[p].remove(q)
                forced[q].remove(p)

            elif action == "off":
                p, q = args
                allowed[p].add(q)
                allowed[q].add(p)

            elif action == "merge":
                a, b, p, q, s, t = args
                end[a], end[b] = p, q
                size[a], size[b] = s, t

    # Do one runthrough of the grid.

    for x, y in cells:
        c = grid[y][x]

        if c in pipes:
            p = (x, y)
            wanted = {
                (x + dx, y + dy)
                for dx, dy in pipes[c]
            }

            for q in wanted:
                force(p, q)

            for q in allowed[p] - wanted:
                forbid(p, q)

    propagate(todo)

    # If deduction alone isn't sufficient, try connections and
    # backtrack whenever a contradiction is discovered.

    stack = []

    while True:
        # Pick the tile with the fewest possible remaining shapes.

        p = min(
            (p for p in cells if len(forced[p]) < 2),
            key=lambda p: math.comb(
                len(allowed[p]) - len(forced[p]),
                2 - len(forced[p]),
            ),
            default=None
        )

        if p is None:
            break

        q = min(allowed[p] - forced[p])

        stack.append((len(trail), p, q, False))

        while stack:
            mark, p, q, tried = stack.pop()

            rollback(mark)

            if not tried:
                stack.append((mark, p, q, True))
                force(p, q)
            else:
                forbid(p, q)

            propagate()
            break

        else:
            raise ValueError("No single loop exists")

    # Convert the required connections back into trace characters.

    reverse = {
        frozenset(dirs): c
        for c, dirs in pipes.items()
    }

    for x, y in cells:
        grid[y][x] = reverse[frozenset(
            (qx - x, qy - y)
            for qx, qy in forced[x, y]
        )]

    return timecost(grid)


grid = [list(row) for row in data]
print("Part 1:", part1(grid))
print("Part 2:", part2(grid))
