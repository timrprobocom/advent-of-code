import os 
import sys
import math
import itertools
import heapq
from collections import defaultdict

day = os.path.splitext(os.path.basename(__file__))[0][:5]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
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
#########################"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()
data = data.split("\n\n")

directions = ((0,1),(1,0),(0,-1),(-1,0))

class Grid:
    def __init__(self, grid):
        bots = []
        tgts = set()
        walls = set()

        for y,row in enumerate(grid):
            for x,ch in enumerate(row):
                if ch == '@':
                    bots.append((x,y))
                elif ch == 'S':
                    tgts.add((x,y))
                elif ch == '#':
                    walls.add((x,y))

        self.bots = tuple(bots)
        self.tgts = tgts
        self.walls = walls

    # BFS.

    def bfs(self, bot):
        queue = [(bot,1)]
        seen = set()

        while queue:
            bot,length = queue.pop(0)
            seen.add( bot )
            for d in directions:
                pt = (bot[0]+d[0], bot[1]+d[1])
                if pt in self.tgts:
                    return length
                if pt not in seen and pt not in self.walls:
                    queue.append( (pt,length+1) )
        return -1

    # Compute distance from the shelter back to its bot.  We use this
    # with a priority queue to prioritize the final BFS.

    def bfs2(self, tgt):
        queue = [(tgt,0)]
        dist = {tgt: 0}

        while queue:
            bot, length = queue.pop(0)
            for d in directions:
                pt = (bot[0]+d[0], bot[1]+d[1])
                if pt not in dist and pt not in self.walls:
                    dist[pt] = length+1
                    queue.append( (pt, length+1) )
        return dist

    # Now, state is all three bot positions.

    def bfsall(self):
        shelterdist = {}
        for tgt in self.tgts:
            shelterdist.update( self.bfs2(tgt) )

        # This prints the part 1 score.
        if DEBUG:
            print(sum(shelterdist[bot] for bot in self.bots))

        # This position's score is the largest distance remaining.

        def get_score(robots):
            return max(shelterdist[bot] for bot in robots)

        def step(bot,d):
            pt = (bot[0]+d[0], bot[1]+d[1])
            return pt if pt not in self.walls else bot

        dst = {}
        dst[self.bots] = 0
        fscore = {self.bots: get_score(self.bots)}
        dijk_q = [(fscore[self.bots], fscore[self.bots], self.bots)]

        while dijk_q:
            pri, hscore, bots = heapq.heappop(dijk_q)
            # If this is not better than the best path so far, skip it.
            if pri > fscore[bots]:
                continue
            # If all bots are at distance zero, winner.
            if hscore == 0:
                return pri

            for d in directions:
                nextset = tuple(step(bot,d) for bot in bots)
                if nextset not in dst or dst[nextset] > dst[bots]+1:
                    dst[nextset] = dst[bots] + 1
                    cur_hscore = get_score(nextset)
                    fscore[nextset] = dst[nextset] + cur_hscore
                    heapq.heappush(dijk_q, (fscore[nextset], cur_hscore, nextset))

        return -1


def part1( grids ):
    total = 1
    for grid in grids:
        sumx = sum(grid.bfs(bot) for bot in grid.bots)
        if DEBUG:
            print("---",sumx)
        total *= sumx
    return total

def part2(grids):
    total = 1
    for grid in grids:
        t = grid.bfsall()
        if DEBUG:
            print("---", t)
        total *= t
    return total

grids = []
for chunk in data:
    grids.append( Grid(chunk.splitlines()) )

print("Part 1:", part1(grids))
print("Part 2:", part2(grids))
