import os
import sys
import collections

day = os.path.splitext(os.path.basename(__file__))[0]

TEST = 'test' in sys.argv
DEBUG = 'debug' in sys.argv

test = """\
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76"""

if TEST:
    data = test
else:
    data = open(day+'.txt').read()

data = list(int(k) for k in data.splitlines())

def part1(data):
    ctr = collections.Counter(data)
    cmn = ctr.most_common()
    part1 = cmn[0][0]*cmn[1][0]*cmn[2][0]
    part2 = cmn[-3][0]*cmn[-2][0]*cmn[-1][0]
    return part1, part2
    

p1, p2 = part1(data)
print("Part 1:", p1)
print("Part 2:", p2)
