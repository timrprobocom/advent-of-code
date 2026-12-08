import os 
import sys
import itertools
from collections import defaultdict

day = os.path.splitext(os.path.basename(__file__))[0][:5]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
A is at 10606,13707
B is +17,-161 from A
C is -91,+60 from D
E is at 10379,13888
G is +0,-0 from H
SHOVEL is between F and C
F is at 9960,13817
D is between E and B"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()
data = data.splitlines()


def printrows(rows):
    # Extract all keys.
    keys = set()
    for k,v in rows.items():
        keys.add(k)
        keys |= set(v)
    keys = sorted(keys)
    print("      ",end='')
    for k in keys:
        print("%6.6s" % k, end='')
    print()
    for base,row in rows.items():
        print("%6.6s" % base, end='')
        for k in keys:
            if k in row:
                print("%6.1f" % row[k].real, end='' )
            else:
                print("      ", end='')
        print()
    
# This sucks.  X is the same as CD.  CD is the same as TGKW.
#
#X is between PCH and FTH
#CD is between FTH and PCH
#CD is +80,+71 from PVDV
#TGKW is +80,+71 from PVDV
#TGKW is between VH and NFS
#CNGCN is +75,+92 from VH
#CNGCN is +75,+92 from TBPKV
#TNJBVT is -168,+33 from NFS

# No, I didn't write this, but I can explain it.

# We construct a gaussian of linear equations, using complex
# numbers to store the X,Y coordinates.  We then solve it
# using Gaussian elimination.

def C(s):
    return complex(*map(int, s.split(',')))

# Gaussian elimination.

epsilon = 1e-9

def nonzero(v):
    return abs(v) > epsilon

def elim(a, b, p):
    f = a[p]
    if nonzero(f):
        for k in b: 
            a[k] -= f * b[k]

def gaussian(data):
    rows = {}
    for line in data:
        # Convert each line into an equation.  Remember this.
        match line.split():
            case a, _, 'at', xy:
                r = {a: 1, '': C(xy)}
            case a, _, d, 'from', b:
                r = {a: 1, b: -1, '': C(d)}
            case a, _, 'between', b, _, c:
                r = {a: 2, b: -1, c: -1, '': 0j}

        # Reduce.
        row = defaultdict(float, r)
        for p, pr in rows.items(): 
            elim(row, pr, p)

        # Pick the first match to reduce again.
        p = next(k for k in row if k and nonzero(row[k]))
        if p:
            c = row[p]
            for k in row:
                row[k] /= c
            for o in rows.values():
                elim(o, row, p)
            rows[p] = row
    return rows

def part1(rows, look):
    pt = rows[look]['']
    return int(pt.real), int(pt.imag)

rows = gaussian(data)
print("Part 1:", part1(rows, 'SHOVEL'))
if not TEST:
    print("Part 2:", part1(rows, 'X'))
