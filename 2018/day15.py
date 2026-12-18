import sys
import copy

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
#########
#G..G..G#
#.......#
#.......#
#G..E..G#
#.......#
#.......#
#G..G..G#
#########"""

if TEST:
    data = test
else:
    data = open('day15.txt').read()

data = data.splitlines()

class Unit:
    def __init__(self,which,x,y):
        self.which = which
        self.x = x
        self.y = y
        self.hp = 200
    def __repr__(self):
        return '(Unit=%c at %d,%d hp=%d)' % (self.which,self.x,self.y,self.hp)
    def __lt__(self,other):
        if self.y == other.y:
            return self.x < other.x
        return self.y < other.y

def makegrid(lines):
    global units
    grid = []
    units = []
    for y,ln in enumerate(lines):
        row = list(ln.strip())
        grid.append( row )
        for x,c in enumerate(row):
            if c in 'EG':
                units.append( Unit( c, x, y ) )
    return grid,units

def find( x, y ):
    for unit in units:
        if unit.x == x and unit.y == y:
            return unit
    return None

def printgrid(grid):
    for row in grid:
        print( ''.join(row) )

def find_attack( grid, x, y, e ):
    picks = list(find(x+dx,y+dy) for dx,dy in moves if grid[y+dy][x+dx] == e)
    if picks:
        minhp = min(x.hp for x in picks)
        picks = list(x for x in picks if x.hp== minhp)
        return picks[0]
    return None



def find_target_cells( grid, unit ):
    # A target is an open cell adjacent to an enemy.

    mygrid = copy.deepcopy(grid)
    etype = other[unit.which]
    targets = []
    curr = [ [(unit.x,unit.y)] ]

    while not targets and curr:
        poss = []
        for path in curr:
            x,y = path[-1]

            tgt = find_attack( grid, x, y, etype )
            if tgt:
                targets.append( path[1:] )
            
            # Check all 4 directions for new places.

            for dx,dy in moves:
                if mygrid[y+dy][x+dx] == '.':
                    poss.append( path + [(x+dx,y+dy)] )
                    mygrid[y+dy][x+dx] = 'x'

        curr = poss

    if not targets:
        return None

    if len(targets) > 1:
        # Choose the target whose first step occurs first in reading order.
        targets.sort( key=lambda k: (k[-1][1], k[-1][0], k[0][1],k[0][0]) )

    return targets[0]


moves = ((0,-1),(-1,0),(1,0),(0,1))
other = {'E':'G', 'G':'E'}
attack = {'E':3, 'G':3}


# For each player in reading order
#   Find the closest target cell
#   If distance==0 
#     Then attack
#   Else
#     Choose a direction to step
#     If now adjacent
#        Attack

def do_battle(grid,units):
    rounds = 0
    all_done = False
    while any(u.which=='E' for u in units) and any(u.which=='G' for u in units):
        rounds += 1
        units.sort()

        if DEBUG:
            print( "Round", rounds )
            printgrid(grid)
            for u in units:
                print( u )
        remove = []
        for unit in units[:]:
            all_done = False
            if unit.hp <= 0:
                continue
            if DEBUG:
                print( "Checking unit", unit )
            etype = other[unit.which]

            enemy = find_attack( grid, unit.x, unit.y, etype )
            if not enemy:
                # No one to attack, so go find a move to make.

                tgt =  find_target_cells( grid, unit )
                if not tgt:
                    continue

                if DEBUG:
                    print( "Found target", tgt )
                top = tgt[0]

                # Take a step towards tgt[0],tgt[1]

                grid[unit.y][unit.x] = '.'
                grid[top[1]][top[0]] = unit.which
                unit.x = top[0]
                unit.y = top[1]

                enemy = find_attack( grid, unit.x, unit.y, etype )

            if enemy:
                enemy.hp -= attack[unit.which]
                if enemy.hp <= 0:
                    grid[enemy.y][enemy.x] = '.'
                    units.remove( enemy )
                    if not any(u for u in units if u.which==enemy.which):
                        all_done = True
                        if DEBUG:
                            print( "**** DONE" )

    return rounds if all_done else rounds-1

def part1( data, part ):
    top = 4 if part==1 else 20
    for i in range(3,top):
        if DEBUG:
            print( "ATP", i )
        attack['E'] = i
        grid,units = makegrid(data)
        elfcount0 = sum(u.which=='E' for u in units)
        rounds = do_battle(grid,units)
        if DEBUG:
            printgrid(grid)
        elfcount1 = sum(u.which=='G' for u in units)
        if elfcount0 == elfcount1:
            break
        elif DEBUG:
            print( "Some elves died.", elfcount0, elfcount1 )

    sumhp = sum(u.hp for u in units)

    if DEBUG:
        for u in units:
            print(u)
        if any(u.which=='E' for u in units):
            print( "Elves won" )
        else:
            print( "Goblins won" )
        print( rounds,sumhp,rounds*sumx )

    return rounds*sumhp

print("Part 1:", part1(data,1))
print("Part 2:", part1(data,2))
